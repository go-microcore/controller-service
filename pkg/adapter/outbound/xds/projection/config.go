// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultDomain is the fallback virtual host domain that matches requests
	// regardless of their Host or :authority header.
	DefaultDomain = "*"

	// HTTP

	// DefaultHTTPListenerAddress is the default network address for the HTTP listener.
	DefaultHTTPListenerAddress = "0.0.0.0"

	// DefaultHTTPListenerPort is the default port for incoming HTTP connections.
	DefaultHTTPListenerPort = uint32(8080)

	// DefaultHTTPCORSAllowOriginRegex defines the default regular expression
	// matching allowed HTTP origins.
	DefaultHTTPCORSAllowOriginRegex = ".*"

	// DefaultHTTPCORSAllowMethods defines the default allowed HTTP methods.
	DefaultHTTPCORSAllowMethods = "*"

	// DefaultHTTPCORSAllowHeaders defines the default allowed HTTP request headers.
	DefaultHTTPCORSAllowHeaders = "*"

	// DefaultHTTPCORSExposeHeaders defines the default HTTP response headers
	// exposed to browser clients.
	DefaultHTTPCORSExposeHeaders = "x-trace-id"

	// DefaultHTTPCORSMaxAge defines how long browsers may cache CORS preflight
	// responses. The duration is 24 hours.
	DefaultHTTPCORSMaxAge = 24 * time.Hour

	// HTTPS

	// DefaultHTTPSListenerAddress is the default network address for the HTTPS listener.
	DefaultHTTPSListenerAddress = "0.0.0.0"

	// DefaultHTTPSListenerPort is the default port for incoming HTTPS connections.
	DefaultHTTPSListenerPort = uint32(8443)

	// gRPC

	// DefaultGRPCListenerAddress is the default network address for the native gRPC listener.
	DefaultGRPCListenerAddress = "0.0.0.0"

	// DefaultGRPCListenerPort is the default port for incoming plaintext gRPC connections.
	DefaultGRPCListenerPort = uint32(8081)

	// TLS

	// DefaultTLSEnabled specifies whether TLS is enabled.
	DefaultTLSEnabled = false

	// DefaultTLSRedirect specifies whether HTTP requests are redirected to HTTPS.
	DefaultTLSRedirect = false

	// DefaultTLSCertFile specifies the path to the TLS certificate file.
	DefaultTLSCertFile = "/etc/microcore/certs/server/fullchain.pem"

	// DefaultTLSPrivateKeyFile specifies the path to the TLS private key file.
	DefaultTLSPrivateKeyFile = "/etc/microcore/certs/server/privkey.pem"

	// Health

	// DefaultHealthCheckTimeout defines the maximum time Envoy waits
	// for a health check response.
	DefaultHealthCheckTimeout = 3 * time.Second

	// DefaultHealthCheckInterval defines the interval between consecutive
	// health check attempts for healthy endpoints.
	DefaultHealthCheckInterval = 10 * time.Second

	// DefaultHealthCheckInitialJitter defines the maximum random delay
	// before the first health check.
	DefaultHealthCheckInitialJitter = 2 * time.Second

	// DefaultHealthCheckIntervalJitterPercent defines the maximum additional
	// delay between health checks as a percentage of the configured interval.
	DefaultHealthCheckIntervalJitterPercent = uint32(20)

	// DefaultHealthCheckUnhealthyThreshold defines the number of consecutive
	// failed health checks required to mark an endpoint unhealthy.
	DefaultHealthCheckUnhealthyThreshold = uint32(3)

	// DefaultHealthCheckHealthyThreshold defines the number of consecutive
	// successful health checks required to mark an unhealthy endpoint healthy.
	DefaultHealthCheckHealthyThreshold = uint32(2)

	// DefaultHealthCheckReuseConnection defines whether Envoy reuses
	// connections between consecutive health checks.
	DefaultHealthCheckReuseConnection = true

	// DefaultHealthCheckNoTrafficInterval defines the health check interval
	// when the cluster has not received any traffic.
	DefaultHealthCheckNoTrafficInterval = 60 * time.Second

	// DefaultHealthCheckUnhealthyInterval defines the health check interval
	// for endpoints currently marked as unhealthy.
	DefaultHealthCheckUnhealthyInterval = 5 * time.Second

	// Transcoder

	// DefaultTranscoderAddWhitespace defines whether JSON output
	// contains additional whitespace and indentation.
	DefaultTranscoderAddWhitespace = true

	// DefaultTranscoderAlwaysPrintPrimitiveFields defines whether primitive
	// fields with default values are included in JSON output.
	DefaultTranscoderAlwaysPrintPrimitiveFields = true

	// DefaultTranscoderPreserveProtoFieldNames defines whether original
	// protobuf field names are preserved in JSON output.
	DefaultTranscoderPreserveProtoFieldNames = false

	// DefaultTranscoderIgnoreUnknownQueryParameters defines whether
	// unknown query parameters are ignored during transcoding.
	DefaultTranscoderIgnoreUnknownQueryParameters = true

	// DefaultTranscoderMaxRequestBodySize defines the maximum HTTP request
	// body size accepted by the transcoder, in bytes (4 MiB).
	DefaultTranscoderMaxRequestBodySize = uint32(4 * 1024 * 1024)

	// DefaultTranscoderMaxResponseBodySize defines the maximum HTTP response
	// body size produced by the transcoder, in bytes (4 MiB).
	DefaultTranscoderMaxResponseBodySize = uint32(4 * 1024 * 1024)

	// GeoIP

	// DefaultGeoIPDBFile specifies the path to the GeoIP DB file.
	DefaultGeoIPDBFile = "/etc/geoip/GeoLite2-City.mmdb"

	// DefaultGeoIPXffNumTrustedHops defines the number of trusted proxy hops
	// in the X-Forwarded-For header used to determine the client's original IP address.
	DefaultGeoIPXffNumTrustedHops = uint32(1)
)

type (
	// Config defines xds projection configuration.
	Config struct {
		Domain      string
		HTTP        *HTTPConfig
		HTTPS       *HTTPSConfig
		GRPC        *GRPCConfig
		TLS         *TLSConfig
		HealthCheck *HealthCheckConfig
		Transcoder  *TranscoderConfig
		GeoIP       *GeoIPConfig
	}

	// HTTPConfig defines HTTP configuration.
	HTTPConfig struct {
		Listener *HTTPListenerConfig
		CORS     *HTTPCORSConfig
	}

	// HTTPListenerConfig defines HTTP listener configuration.
	HTTPListenerConfig struct {
		Address string
		Port    uint32
	}

	// HTTPCORSConfig defines HTTP CORS configuration.
	HTTPCORSConfig struct {
		AllowOriginRegex string
		AllowMethods     string
		AllowHeaders     string
		ExposeHeaders    string
		MaxAge           time.Duration
	}

	// HTTPSConfig defines HTTPS configuration.
	HTTPSConfig struct {
		Listener *HTTPSListenerConfig
	}

	// HTTPSListenerConfig defines HTTPS listener configuration.
	HTTPSListenerConfig struct {
		Address string
		Port    uint32
	}

	// GRPCConfig defines GRPC configuration.
	GRPCConfig struct {
		Listener *GRPCListenerConfig
	}

	// GRPCListenerConfig defines GRPC listener configuration.
	GRPCListenerConfig struct {
		Address string
		Port    uint32
	}

	// TLSConfig defines TLS configuration.
	TLSConfig struct {
		Enabled        bool
		Redirect       bool
		CertFile       string
		PrivateKeyFile string
	}

	// HealthCheckConfig defines Envoy health check configuration.
	HealthCheckConfig struct {
		Timeout               time.Duration
		Interval              time.Duration
		InitialJitter         time.Duration
		IntervalJitterPercent uint32
		UnhealthyThreshold    uint32
		HealthyThreshold      uint32
		ReuseConnection       bool
		NoTrafficInterval     time.Duration
		UnhealthyInterval     time.Duration
	}

	// TranscoderConfig defines gRPC JSON transcoder configuration.
	TranscoderConfig struct {
		AddWhitespace                bool
		AlwaysPrintPrimitiveFields   bool
		PreserveProtoFieldNames      bool
		IgnoreUnknownQueryParameters bool
		MaxRequestBodySize           uint32
		MaxResponseBodySize          uint32
	}

	// GeoIPConfig defines GeoIPConfig configuration.
	GeoIPConfig struct {
		DBFile            string
		XffNumTrustedHops uint32
	}
)

// NewConfig creates and validates xds projection configuration.
func NewConfig() *Config {
	return &Config{
		Domain: env.StrDefault(
			"GATEWAY_DOMAIN",
			DefaultDomain,
		),
		HTTP: &HTTPConfig{
			Listener: &HTTPListenerConfig{
				Address: env.StrDefault(
					"GATEWAY_HTTP_LISTENER_ADDRESS",
					DefaultHTTPListenerAddress,
				),
				Port: env.Uint32Default(
					"GATEWAY_HTTP_LISTENER_PORT",
					DefaultHTTPListenerPort,
				),
			},
			CORS: &HTTPCORSConfig{
				AllowOriginRegex: env.StrDefault(
					"GATEWAY_HTTP_CORS_ALLOW_ORIGIN_REGEX",
					DefaultHTTPCORSAllowOriginRegex,
				),
				AllowMethods: env.StrDefault(
					"GATEWAY_HTTP_CORS_ALLOW_METHODS",
					DefaultHTTPCORSAllowMethods,
				),
				AllowHeaders: env.StrDefault(
					"GATEWAY_HTTP_CORS_ALLOW_HEADERS",
					DefaultHTTPCORSAllowHeaders,
				),
				ExposeHeaders: env.StrDefault(
					"GATEWAY_HTTP_CORS_EXPOSE_HEADERS",
					DefaultHTTPCORSExposeHeaders,
				),
				MaxAge: env.DurDefault(
					"GATEWAY_HTTP_CORS_MAX_AGE",
					DefaultHTTPCORSMaxAge,
				),
			},
		},
		HTTPS: &HTTPSConfig{
			Listener: &HTTPSListenerConfig{
				Address: env.StrDefault(
					"GATEWAY_HTTPS_LISTENER_ADDRESS",
					DefaultHTTPSListenerAddress,
				),
				Port: env.Uint32Default(
					"GATEWAY_HTTPS_LISTENER_PORT",
					DefaultHTTPSListenerPort,
				),
			},
		},
		GRPC: &GRPCConfig{
			Listener: &GRPCListenerConfig{
				Address: env.StrDefault(
					"GATEWAY_GRPC_LISTENER_ADDRESS",
					DefaultGRPCListenerAddress,
				),
				Port: env.Uint32Default(
					"GATEWAY_GRPC_LISTENER_PORT",
					DefaultGRPCListenerPort,
				),
			},
		},
		TLS: &TLSConfig{
			Enabled: env.BoolDefault(
				"GATEWAY_TLS_ENABLED",
				DefaultTLSEnabled,
			),
			Redirect: env.BoolDefault(
				"GATEWAY_TLS_REDIRECT",
				DefaultTLSRedirect,
			),
			CertFile: env.StrDefault(
				"GATEWAY_TLS_CERT_FILE",
				DefaultTLSCertFile,
			),
			PrivateKeyFile: env.StrDefault(
				"GATEWAY_TLS_PRIVATE_KEY_FILE",
				DefaultTLSPrivateKeyFile,
			),
		},
		HealthCheck: &HealthCheckConfig{
			Timeout: env.DurDefault(
				"GATEWAY_HEALTH_CHECK_TIMEOUT",
				DefaultHealthCheckTimeout,
			),
			Interval: env.DurDefault(
				"GATEWAY_HEALTH_CHECK_INTERVAL",
				DefaultHealthCheckInterval,
			),
			InitialJitter: env.DurDefault(
				"GATEWAY_HEALTH_CHECK_INITIAL_JITTER",
				DefaultHealthCheckInitialJitter,
			),
			IntervalJitterPercent: env.Uint32Default(
				"GATEWAY_HEALTH_CHECK_INTERVAL_JITTER_PERCENT",
				DefaultHealthCheckIntervalJitterPercent,
			),
			UnhealthyThreshold: env.Uint32Default(
				"GATEWAY_HEALTH_CHECK_UNHEALTHY_THRESHOLD",
				DefaultHealthCheckUnhealthyThreshold,
			),
			HealthyThreshold: env.Uint32Default(
				"GATEWAY_HEALTH_CHECK_HEALTHY_THRESHOLD",
				DefaultHealthCheckHealthyThreshold,
			),
			ReuseConnection: env.BoolDefault(
				"GATEWAY_HEALTH_CHECK_REUSE_CONNECTION",
				DefaultHealthCheckReuseConnection,
			),
			NoTrafficInterval: env.DurDefault(
				"GATEWAY_HEALTH_CHECK_NO_TRAFFIC_INTERVAL",
				DefaultHealthCheckNoTrafficInterval,
			),
			UnhealthyInterval: env.DurDefault(
				"GATEWAY_HEALTH_CHECK_UNHEALTHY_INTERVAL",
				DefaultHealthCheckUnhealthyInterval,
			),
		},
		Transcoder: &TranscoderConfig{
			AddWhitespace: env.BoolDefault(
				"GATEWAY_TRANSCODER_ADD_WHITESPACE",
				DefaultTranscoderAddWhitespace,
			),
			AlwaysPrintPrimitiveFields: env.BoolDefault(
				"GATEWAY_TRANSCODER_ALWAYS_PRINT_PRIMITIVE_FIELDS",
				DefaultTranscoderAlwaysPrintPrimitiveFields,
			),
			PreserveProtoFieldNames: env.BoolDefault(
				"GATEWAY_TRANSCODER_PRESERVE_PROTO_FIELD_NAMES",
				DefaultTranscoderPreserveProtoFieldNames,
			),
			IgnoreUnknownQueryParameters: env.BoolDefault(
				"GATEWAY_TRANSCODER_IGNORE_UNKNOWN_QUERY_PARAMETERS",
				DefaultTranscoderIgnoreUnknownQueryParameters,
			),
			MaxRequestBodySize: env.Uint32Default(
				"GATEWAY_TRANSCODER_MAX_REQUEST_BODY_SIZE",
				DefaultTranscoderMaxRequestBodySize,
			),
			MaxResponseBodySize: env.Uint32Default(
				"GATEWAY_TRANSCODER_MAX_RESPONSE_BODY_SIZE",
				DefaultTranscoderMaxResponseBodySize,
			),
		},
		GeoIP: &GeoIPConfig{
			DBFile: env.StrDefault(
				"GATEWAY_GEOIP_DB_FILE",
				DefaultGeoIPDBFile,
			),
			XffNumTrustedHops: env.Uint32Default(
				"GATEWAY_GEOIP_XFF_NUM_TRUSTED_HOPS",
				DefaultGeoIPXffNumTrustedHops,
			),
		},
	}
}
