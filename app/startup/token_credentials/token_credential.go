package token_credentials

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
	"wrench/app"
	"wrench/app/auth"
	client "wrench/app/clients/http"
	"wrench/app/json_map"
	"wrench/app/manifest/application_settings"
	credential "wrench/app/manifest/token_credential_settings"
)

var credentialMu sync.RWMutex
var tokenCredentials map[string]*auth.TokenData
var CredentialErrors []error

func HasErrors() bool {
	credentialMu.RLock()
	defer credentialMu.RUnlock()
	return len(CredentialErrors) != 0
}

func CurrentErrors() []error {
	credentialMu.RLock()
	defer credentialMu.RUnlock()
	return append([]error(nil), CredentialErrors...)
}

func GetTokenCredentialById(tokenCredentialId string) *auth.TokenData {
	credentialMu.RLock()
	defer credentialMu.RUnlock()
	return tokenCredentials[tokenCredentialId]
}

func LoadTokenCredentialAuthentication() {
	settings := application_settings.ApplicationSettingsStatic.TokenCredentials
	if len(settings) == 0 {
		return
	}
	for {
		refreshCredentials(settings)
		time.Sleep(2 * time.Minute)
	}
}

func refreshCredentials(settings []*credential.TokenCredentialSetting) {
	var failures []error
	for _, setting := range settings {

		if setting.Disabled {
			app.LogWarning(fmt.Sprintf("Token credential '%s' is disabled", setting.Id))
			continue
		}

		tokenData := GetTokenCredentialById(setting.Id)
		if tokenData != nil {
			if !tokenData.IsExpired(5, setting.IsOpaque) {
				continue
			}
		}

		var err error
		if setting.Type == credential.TokenCredentialClientCredential {
			tokenData, err = authenticateClientCredentials(setting)
		} else if setting.Type == credential.TokenCredentialBasicCredential {
			tokenData, err = basicCredentials(setting)
		} else if setting.Type == credential.TokenCredentialCustomAuthentication {
			tokenData, err = customAuthentication(setting)
		}

		if err != nil {
			failures = append(failures, err)
			continue
		}

		if !setting.IsOpaque {
			tokenData.LoadJwtPayload()
		}

		credentialMu.Lock()
		if tokenCredentials == nil {
			tokenCredentials = make(map[string]*auth.TokenData)
		}
		tokenCredentials[setting.Id] = tokenData
		credentialMu.Unlock()
	}

	credentialMu.Lock()
	CredentialErrors = failures
	credentialMu.Unlock()
}

func authenticateClientCredentials(setting *credential.TokenCredentialSetting) (*auth.TokenData, error) {
	request := credentialRequest()
	data := url.Values{}
	data.Set("client_id", setting.ClientCredential.ClientId)
	data.Set("client_secret", setting.ClientCredential.ClientSecret)
	data.Set("grant_type", "client_credentials")

	if len(strings.TrimSpace(setting.ClientCredential.Audiance)) > 0 {
		data.Set("audience", setting.ClientCredential.Audiance)
	}

	request.Body = []byte(data.Encode())
	request.Method = "POST"
	request.Url = setting.AuthEndpoint
	request.TlsId = setting.TlsId
	request.Insecure = setting.Insecure

	request.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.Background()

	response, err := client.HttpClientDo(ctx, request)

	if err != nil {
		// TODO add error flow
		return nil, err
	} else {

		if response.StatusCodeSuccess() {
			tokenData := new(auth.TokenData)
			jsonErr := json.Unmarshal(response.Body, &tokenData)
			if jsonErr != nil {
				return nil, jsonErr
			}

			return tokenData, nil
		}

		return nil, fmt.Errorf("Can't get jwtToken response_status_code: %v settings id %v", response.StatusCode, setting.Id)
	}
}

func basicCredentials(setting *credential.TokenCredentialSetting) (*auth.TokenData, error) {
	request := credentialRequest()

	data := url.Values{}
	data.Set("grant_type", "client_credentials")

	request.Body = []byte(data.Encode())
	request.Method = "POST"
	request.Url = setting.AuthEndpoint

	credential := fmt.Sprintf("%s:%s", setting.Basic.Username, setting.Basic.Password)
	credentialEncoded := base64.StdEncoding.EncodeToString([]byte(credential))

	request.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	request.SetHeader("Authorization", fmt.Sprintf("Basic %s", credentialEncoded))
	request.TlsId = setting.TlsId
	request.Insecure = setting.Insecure

	ctx := context.Background()
	response, err := client.HttpClientDo(ctx, request)

	if err != nil {
		// TODO add error flow
		return nil, err
	} else {

		if response.StatusCodeSuccess() {
			tokenData := new(auth.TokenData)
			jsonErr := json.Unmarshal(response.Body, &tokenData)
			if jsonErr != nil {
				return nil, jsonErr
			}

			return tokenData, nil
		}

		return nil, fmt.Errorf("Can't get jwtToken response_status_code: %v settings id %v", response.StatusCode, setting.Id)
	}
}

func customAuthentication(setting *credential.TokenCredentialSetting) (*auth.TokenData, error) {
	request := credentialRequest()
	isFormUrlencoded := false
	if len(setting.Custom.RequestHeaders) > 0 {
		for key, value := range setting.Custom.RequestHeaders {
			request.SetHeader(key, value)
		}
		value := setting.Custom.RequestHeaders["Content-Type"]
		isFormUrlencoded = value == "application/x-www-form-urlencoded"
	}

	if isFormUrlencoded {
		data := url.Values{}

		for prop, value := range setting.Custom.RequestBody {
			data.Set(prop, value)
		}

		request.Body = []byte(data.Encode())
	} else {
		if len(setting.Custom.RequestBody) > 0 {
			request.Body = getBodyCustomAuthentication(setting.Custom.RequestBody)
		}
	}

	request.Method = string(setting.Custom.Method)
	request.Url = setting.AuthEndpoint
	request.TlsId = setting.TlsId
	request.Insecure = setting.Insecure

	ctx := context.Background()
	response, err := client.HttpClientDo(ctx, request)

	if err != nil {
		// TODO add error flow
		return nil, err
	} else {

		if response.StatusCodeSuccess() {
			tokenData := new(auth.TokenData)

			jsonErr := json.Unmarshal(response.Body, &tokenData.CustomToken)
			if jsonErr != nil {
				return nil, jsonErr
			}

			tokenData.LoadCustomToken(setting.GetForceReloadTimeSecondsValue(),
				setting.Custom.Configs.AccessTokenPropertyName,
				setting.Custom.Configs.TokenType,
				setting.Custom.Configs.HeaderName)

			return tokenData, nil
		}

		return nil, fmt.Errorf("Can't get jwtToken response_status_code: %v settings id %v", response.StatusCode, setting.Id)
	}
}

func getBodyCustomAuthentication(customBody map[string]string) []byte {
	jsonMap := make(map[string]interface{})
	for key, value := range customBody {
		json_map.CreateProperty(jsonMap, key, value)
	}

	jsonArray, _ := json.Marshal(jsonMap)
	return jsonArray
}

func credentialRequest() *client.HttpClientRequestData {
	request := new(client.HttpClientRequestData)
	if cfg := application_settings.ApplicationSettingsStatic; cfg != nil {
		limits := cfg.Service.HTTPFor(nil)
		request.Timeout = limits.RequestTimeout
		request.MaxResponseBodySize = limits.MaxResponseBodySize
	}
	return request
}
