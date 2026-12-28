package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"wrench/app"
	"wrench/app/handlers"
	"wrench/app/manifest/application_settings"
	"wrench/app/startup"
	"wrench/app/startup/connections"
	keys_load "wrench/app/startup/keys"
	"wrench/app/startup/tls_load"
	"wrench/app/startup/token_credentials"
)

func main() {

	app.LoadInstanceID()
	ctx := context.Background()
	app.SetContext(ctx)

	startup.LoadEnvsFiles()

	pathFiles, err := startup.GetFileConfigPath()
	if err != nil {
		app.LogError2(fmt.Sprintf("Error to load files env config: %v", err), err)
	}

	byteArray, err := startup.LoadYamlFile(pathFiles)
	if err != nil {
		app.LogError2(fmt.Sprintf("Error loading YAML: %v", err), err)
	}

	err = startup.LoadAwsSecrets(byteArray)
	if err != nil {
		app.LogError2(fmt.Sprintf("Error loading YAML: %v", err), err)
	}

	byteArray = startup.EnvInterpolation(byteArray)
	applicationSetting, err := application_settings.ParseMapToApplicationSetting(byteArray)

	if err != nil {
		app.LogError2(fmt.Sprintf("Error parse yaml: %v", err), err)
		os.Exit(1)
	}

	application_settings.ApplicationSettingsStatic = applicationSetting
	if api := applicationSetting.Api; api != nil && api.Authorization != nil && api.Authorization.JwksRefreshIntervalInSeconds != 0 {
		if result := api.Authorization.Valid(); result.HasError() {
			fmt.Fprintln(os.Stderr, strings.Join(result.GetErrors(), ", "))
			os.Exit(1)
		}
	}
	if result := applicationSetting.ValidateIdempScopes(); result.HasError() {
		fmt.Fprintln(os.Stderr, strings.Join(result.GetErrors(), ", "))
		os.Exit(1)
	}

	lp := startup.InitLogProvider()
	app.InitLogger(lp)

	traceShutdown := startup.InitTracer()
	if traceShutdown != nil {
		defer traceShutdown(ctx)
	}

	metricShutdown := startup.InitMeter()
	if metricShutdown != nil {
		defer metricShutdown(ctx)
	}
	app.InitMetrics()

	loadBashFiles()

	connections.LoadConnections(ctx)
	keys_load.LoadKeys()
	tls_load.LoadTls(ctx)

	go token_credentials.LoadTokenCredentialAuthentication()
	hanlder := startup.LoadApplicationSettings(ctx, applicationSetting)
	port := getPort()
	app.LogInfo(fmt.Sprintf("Server listen in port %s", port))
	http.ListenAndServe(port, handlers.CaseInsensitiveMux(hanlder))
}

func loadBashFiles() {
	envbashFiles := os.Getenv(app.ENV_RUN_BASH_FILES_BEFORE_STARTUP)

	if len(envbashFiles) == 0 {
		envbashFiles = "wrench/bash/startup.sh"
	}

	bashFiles := strings.Split(envbashFiles, ",")
	bashRun(bashFiles)
}

func bashRun(paths []string) {
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if _, err := os.Stat(path); err != nil {
			app.LogInfo(fmt.Sprintf("file bash %s not found", path))
			continue
		}

		app.LogInfo(fmt.Sprintf("Will process file bash %s", path))
		cmd := exec.Command("/bin/sh", "./"+path)

		output, err := cmd.Output()
		if err != nil {
			app.LogError2(err.Error(), err)
			return
		} else {
			app.LogInfo(string(output))
		}
	}
}

func getPort() string {
	port := os.Getenv(app.ENV_PORT)
	if len(port) == 0 {
		port = ":9090"
	}

	if port[0] != ':' {
		port = ":" + port
	}

	return port
}
