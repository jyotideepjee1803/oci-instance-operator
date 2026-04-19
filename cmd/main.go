/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
*/

package main

import (
	"crypto/tls"
	"flag"
	"os"

	_ "k8s.io/client-go/plugin/pkg/client/auth"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"

	infrav1 "github.com/jyotideepjee1803/oci-instance-operator/api/v1"
	"github.com/jyotideepjee1803/oci-instance-operator/internal/controller"
	"github.com/jyotideepjee1803/oci-instance-operator/pkg/oci"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(infrav1.AddToScheme(scheme))
}

func main() {
	var metricsAddr string
	var metricsCertPath, metricsCertName, metricsCertKey string
	var webhookCertPath, webhookCertName, webhookCertKey string
	var enableLeaderElection bool
	var probeAddr string
	var secureMetrics bool
	var enableHTTP2 bool
	var tlsOpts []func(*tls.Config)

	flag.StringVar(&metricsAddr, "metrics-bind-address", "0",
		"Metrics bind address (use :8443 for HTTPS, :8080 for HTTP, 0 to disable)")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081",
		"Health probe address")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false,
		"Enable leader election")
	flag.BoolVar(&secureMetrics, "metrics-secure", true,
		"Serve metrics over HTTPS")
	flag.StringVar(&webhookCertPath, "webhook-cert-path", "",
		"Webhook cert path")
	flag.StringVar(&webhookCertName, "webhook-cert-name", "tls.crt",
		"Webhook cert file")
	flag.StringVar(&webhookCertKey, "webhook-cert-key", "tls.key",
		"Webhook key file")
	flag.StringVar(&metricsCertPath, "metrics-cert-path", "",
		"Metrics cert path")
	flag.StringVar(&metricsCertName, "metrics-cert-name", "tls.crt",
		"Metrics cert file")
	flag.StringVar(&metricsCertKey, "metrics-cert-key", "tls.key",
		"Metrics key file")
	flag.BoolVar(&enableHTTP2, "enable-http2", false,
		"Enable HTTP/2")

	opts := zap.Options{Development: true}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	// Disable HTTP/2 if not enabled
	if !enableHTTP2 {
		tlsOpts = append(tlsOpts, func(c *tls.Config) {
			setupLog.Info("Disabling HTTP/2")
			c.NextProtos = []string{"http/1.1"}
		})
	}

	webhookServer := webhook.NewServer(webhook.Options{
		TLSOpts: tlsOpts,
	})

	metricsServerOptions := metricsserver.Options{
		BindAddress:   metricsAddr,
		SecureServing: secureMetrics,
		TLSOpts:       tlsOpts,
	}

	if secureMetrics {
		metricsServerOptions.FilterProvider = filters.WithAuthenticationAndAuthorization
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsServerOptions,
		WebhookServer:          webhookServer,
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "oci-instance-operator-lock",
	})
	if err != nil {
		setupLog.Error(err, "Failed to start manager")
		os.Exit(1)
	}

	// Initialize OCI Compute Service
	computeSvc, err := oci.NewComputeService()
	if err != nil {
		setupLog.Error(err, "Failed to create OCI compute service")
		os.Exit(1)
	}

	// Inject service into controller
	if err := (&controller.OCIInstanceReconciler{
		Client:         mgr.GetClient(),
		Scheme:         mgr.GetScheme(),
		ComputeService: computeSvc,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "Failed to create controller", "controller", "OCIInstance")
		os.Exit(1)
	}

	// Health checks
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "Failed to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "Failed to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("Starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "Failed to run manager")
		os.Exit(1)
	}
}
