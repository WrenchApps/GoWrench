package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	"wrench/app"
	client "wrench/app/clients/http"
	"wrench/app/handlers"
	"wrench/app/manifest/application_settings"
	"wrench/app/manifest/service_settings"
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
	timeout, err := shutdownTimeout(os.Getenv("SHUTDOWN_TIMEOUT_SECONDS"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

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

	if result := applicationSetting.ValidateActionExpressions(); result.HasError() {
		fmt.Fprintln(os.Stderr, strings.Join(result.GetErrors(), ", "))
		os.Exit(1)
	}
	if result := applicationSetting.ValidateFlows(); result.HasError() {
		fmt.Fprintln(os.Stderr, strings.Join(result.GetErrors(), ", "))
		os.Exit(1)
	}
	if contract := applicationSetting.Contract; contract != nil {
		if result := contract.Valid(); result.HasError() {
			fmt.Fprintln(os.Stderr, strings.Join(result.GetErrors(), ", "))
			os.Exit(1)
		}
	}

	if err := applicationSetting.PrepareSecurity(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := connections.LoadStorage(ctx, applicationSetting); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	application_settings.ApplicationSettingsStatic = applicationSetting
	if result := applicationSetting.ValidateCircuitBreakers(); result.HasError() {
		fmt.Fprintln(os.Stderr, strings.Join(result.GetErrors(), ", "))
		os.Exit(1)
	}
	if result := applicationSetting.ValidateStreaming(); result.HasError() {
		fmt.Fprintln(os.Stderr, strings.Join(result.GetErrors(), ", "))
		os.Exit(1)
	}
	if result := applicationSetting.ValidateTLSVerification(); result.HasError() {
		fmt.Fprintln(os.Stderr, strings.Join(result.GetErrors(), ", "))
		os.Exit(1)
	}
	if len(applicationSetting.InsecureTLSFields()) > 0 {
		app.LogWarning("TLS certificate verification disabled for one or more HTTP requests or token credentials")
	}
	if svc := applicationSetting.Service; svc != nil && svc.Otel != nil && svc.Otel.Enable {
		origin, err := svc.Otel.CollectorOrigin()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if strings.HasPrefix(origin, "http://") {
			app.LogWarning("OTLP collector uses plaintext HTTP")
		}
	}
	if api := applicationSetting.Api; api != nil && api.Authorization != nil {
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
	metricShutdown := startup.InitMeter()
	app.InitMetrics()

	loadBashFiles()

	connections.LoadConnections(ctx)
	keys_load.LoadKeys()
	tls_load.LoadTls(ctx)
	serverTLS, err := tls_load.ServerConfig(applicationSetting)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	workerCtx, cancelWorker := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	go func() { defer close(workerDone); token_credentials.Run(workerCtx) }()
	handler := startup.LoadApplicationSettings(ctx, applicationSetting)
	port := getPort()
	app.LogInfo(fmt.Sprintf("Server listen in port %s", port))
	server := newHTTPServer(port, handlers.CaseInsensitiveMux(handler), applicationSetting.Service.HTTPFor(nil))
	server.TLSConfig = serverTLS
	signals, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() {
		if serverTLS != nil {
			done <- server.ListenAndServeTLS("", "")
			return
		}
		done <- server.ListenAndServe()
	}()
	select {
	case err := <-done:
		app.LogError2("HTTP server stopped", err)
	case <-signals.Done():
		stop()
	}
	cancelWorker()
	shutdown, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := drainHTTP(shutdown, server); err != nil {
		app.LogError2("HTTP shutdown failed", err)
	}
	var logShutdown func(context.Context) error
	if lp != nil {
		logShutdown = lp.Shutdown
	}
	if err := finishShutdown(shutdown, workerDone, metricShutdown, traceShutdown, logShutdown); err != nil {
		fmt.Fprintln(os.Stderr, "background shutdown incomplete:", err)
	}
}

func finishShutdown(ctx context.Context, workerDone <-chan struct{}, exporters ...func(context.Context) error) error {
	done := make(chan error, 1)
	go func() {
		select {
		case <-workerDone:
		case <-ctx.Done():
			return
		}
		client.CloseIdleConnections()
		err := connections.Close(ctx)
		for _, stop := range exporters {
			if stop != nil {
				err = errors.Join(err, stop(ctx))
			}
		}
		done <- err
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func newHTTPServer(port string, handler http.Handler, cfg service_settings.HTTPSettings) *http.Server {
	return &http.Server{Addr: port, Handler: handler, ReadHeaderTimeout: cfg.ReadHeaderTimeout, ReadTimeout: cfg.ReadTimeout, WriteTimeout: cfg.WriteTimeout, IdleTimeout: cfg.IdleTimeout}
}

func shutdownTimeout(value string) (time.Duration, error) {
	if value == "" {
		return 30 * time.Second, nil
	}
	n, err := strconv.ParseInt(value, 10, 32)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("SHUTDOWN_TIMEOUT_SECONDS must be a positive integer")
	}
	return time.Duration(n) * time.Second, nil
}

func drainHTTP(ctx context.Context, server *http.Server) error {
	if err := server.Shutdown(ctx); err != nil {
		_ = server.Close()
		return err
	}
	return nil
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
