// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	xdscluster "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	xdmutation "github.com/envoyproxy/go-control-plane/envoy/config/common/mutation_rules/v3"
	xdscore "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	xdsendpoint "github.com/envoyproxy/go-control-plane/envoy/config/endpoint/v3"
	xdlistener "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	xdsroute "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	xdcors "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/cors/v3"
	xdgeoip "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/geoip/v3"
	xdstranscoder "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/grpc_json_transcoder/v3"
	xdrouter "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/router/v3"
	xdtransform "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/transform/v3"
	xdshcm "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	xdgeoipcommon "github.com/envoyproxy/go-control-plane/envoy/extensions/geoip_providers/common/v3"
	xdmaxmind "github.com/envoyproxy/go-control-plane/envoy/extensions/geoip_providers/maxmind/v3"
	xdstls "github.com/envoyproxy/go-control-plane/envoy/extensions/transport_sockets/tls/v3"
	xdhttp "github.com/envoyproxy/go-control-plane/envoy/extensions/upstreams/http/v3"
	xdsmatcher "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"
	xdscachetypes "github.com/envoyproxy/go-control-plane/pkg/cache/types"
	xdscache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	xdsresource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"github.com/google/uuid"
	controllercommonv1 "go.microcore.dev/controller-contract/gen/microcore/controller/common/v1"
	"go.microcore.dev/controller-service/pkg/domain"
	instancesrepo "go.microcore.dev/controller-service/pkg/port/outbound/instances/repository"
	"go.microcore.dev/controller-service/pkg/port/outbound/xds/projection"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type (
	// AdapterConfig provides xds projection adapter configuration.
	AdapterConfig struct {
		Config              *Config
		Logger              *slog.Logger
		InstancesRepository instancesrepo.Repository
		Snapshot            xdscache.SnapshotCache
	}

	adapter struct {
		config              *Config
		logger              *slog.Logger
		instancesRepository instancesrepo.Repository
		snapshot            xdscache.SnapshotCache
	}
)

const (
	globalSnapshotKey     = "global"
	clusterConnectTimeout = 5 * time.Second
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) projection.Projection {
	return &adapter{
		config:              config.Config,
		logger:              config.Logger,
		instancesRepository: config.InstancesRepository,
		snapshot:            config.Snapshot,
	}
}

func (a *adapter) Build(ctx context.Context) error {
	instances, err := a.instancesRepository.Search(
		ctx,
		instancesrepo.SearchData{},
	)
	if err != nil {
		return fmt.Errorf("search instances: %w", err)
	}

	transcoderConfigs, err := a.buildTranscoderConfig(instances)
	if err != nil {
		return fmt.Errorf("build transcoder config: %w", err)
	}

	listeners, err := a.buildListeners()
	if err != nil {
		return fmt.Errorf("build listeners: %w", err)
	}

	routes, err := a.buildRoutes(instances)
	if err != nil {
		return fmt.Errorf("build routes: %w", err)
	}

	clusters, err := a.buildClusters(instances)
	if err != nil {
		return fmt.Errorf("build clusters: %w", err)
	}

	snapshot, err := xdscache.NewSnapshot(
		uuid.NewString(),
		map[xdsresource.Type][]xdscachetypes.Resource{
			xdsresource.ListenerType:        listeners,
			xdsresource.RouteType:           routes,
			xdsresource.ClusterType:         clusters,
			xdsresource.EndpointType:        a.buildEndpoints(ctx, instances),
			xdsresource.ExtensionConfigType: transcoderConfigs,
		},
	)
	if err != nil {
		return fmt.Errorf("new xds snapshot: %w", err)
	}

	if err := snapshot.Consistent(); err != nil {
		return fmt.Errorf("validate xds snapshot: %w", err)
	}

	if err := a.snapshot.SetSnapshot(
		ctx,
		globalSnapshotKey,
		snapshot,
	); err != nil {
		return fmt.Errorf("set xds snapshot: %w", err)
	}

	a.logger.DebugContext(ctx, "build complete")

	return nil
}

func (a *adapter) buildListeners() ([]xdscachetypes.Resource, error) {
	httpConnectionManager, err := a.buildHTTPConnectionManager()
	if err != nil {
		return nil, fmt.Errorf("build http connection manager: %w", err)
	}

	grpcConnectionManager, err := a.buildGRPCConnectionManager()
	if err != nil {
		return nil, fmt.Errorf("build grpc connection manager: %w", err)
	}

	var httpListenerHCM *anypb.Any

	if a.config.TLS.Enabled && a.config.TLS.Redirect {
		httpListenerHCM, err = a.buildHTTPRedirectConnectionManager()
		if err != nil {
			return nil, fmt.Errorf(
				"build http redirect connection manager: %w",
				err,
			)
		}
	} else {
		httpListenerHCM = httpConnectionManager
	}

	const maxListeners = 3

	listeners := make([]xdscachetypes.Resource, 0, maxListeners)

	listeners = append(
		listeners,
		a.buildHTTPListener(httpListenerHCM),
		a.buildGRPCListener(grpcConnectionManager),
	)

	if !a.config.TLS.Enabled {
		return listeners, nil
	}

	httpsListener, err := a.buildHTTPSListener(httpConnectionManager)
	if err != nil {
		return nil, fmt.Errorf("build https listener: %w", err)
	}

	listeners = append(listeners, httpsListener)

	return listeners, nil
}

func (a *adapter) buildHTTPConnectionManager() (*anypb.Any, error) {
	geoIPConfig, err := anypb.New(&xdmaxmind.MaxMindConfig{
		CommonProviderConfig: &xdgeoipcommon.CommonGeoipProviderConfig{
			GeoFieldKeys: &xdgeoipcommon.CommonGeoipProviderConfig_GeolocationFieldKeys{
				Country: "country",
				City:    "city",
				Region:  "region",
			},
		},
		CityDbPath: a.config.GeoIP.DBFile,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal geoip config: %w", err)
	}

	geoipFilterConfig, err := anypb.New(&xdgeoip.Geoip{
		XffConfig: &xdgeoip.Geoip_XffConfig{
			XffNumTrustedHops: a.config.GeoIP.XffNumTrustedHops,
		},
		Provider: &xdscore.TypedExtensionConfig{
			Name:        "envoy.geoip_providers.maxmind",
			TypedConfig: geoIPConfig,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal geoip filter config: %w", err)
	}

	transformConfig, err := anypb.New(&xdtransform.TransformConfig{
		RequestTransformation: &xdtransform.Transformation{
			HeadersMutations: []*xdmutation.HeaderMutation{
				{
					Action: &xdmutation.HeaderMutation_Append{
						Append: &xdscore.HeaderValueOption{
							Header: &xdscore.HeaderValue{
								Key:   "x-client-ip",
								Value: "%DOWNSTREAM_REMOTE_ADDRESS_WITHOUT_PORT%",
							},
							AppendAction: xdscore.HeaderValueOption_OVERWRITE_IF_EXISTS_OR_ADD,
						},
					},
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal transform config: %w", err)
	}

	corsConfig, err := anypb.New(&xdcors.Cors{})
	if err != nil {
		return nil, fmt.Errorf("marshal cors config: %w", err)
	}

	routerConfig, err := anypb.New(&xdrouter.Router{})
	if err != nil {
		return nil, fmt.Errorf("marshal router config: %w", err)
	}

	resource, err := anypb.New(&xdshcm.HttpConnectionManager{
		StatPrefix: "http",
		CodecType:  xdshcm.HttpConnectionManager_AUTO,
		RouteSpecifier: &xdshcm.HttpConnectionManager_Rds{
			Rds: &xdshcm.Rds{
				ConfigSource: &xdscore.ConfigSource{
					ConfigSourceSpecifier: &xdscore.ConfigSource_Ads{
						Ads: &xdscore.AggregatedConfigSource{},
					},
					ResourceApiVersion: xdscore.ApiVersion_V3,
				},
				RouteConfigName: "http_routes",
			},
		},
		HttpFilters: []*xdshcm.HttpFilter{
			{
				Name: "envoy.filters.http.cors",
				ConfigType: &xdshcm.HttpFilter_TypedConfig{
					TypedConfig: corsConfig,
				},
			},
			{
				Name: "envoy.filters.http.geoip",
				ConfigType: &xdshcm.HttpFilter_TypedConfig{
					TypedConfig: geoipFilterConfig,
				},
			},
			{
				Name: "envoy.filters.http.transform",
				ConfigType: &xdshcm.HttpFilter_TypedConfig{
					TypedConfig: transformConfig,
				},
			},
			{
				Name: "envoy.filters.http.grpc_json_transcoder",
				ConfigType: &xdshcm.HttpFilter_ConfigDiscovery{
					ConfigDiscovery: &xdscore.ExtensionConfigSource{
						ConfigSource: &xdscore.ConfigSource{
							ConfigSourceSpecifier: &xdscore.ConfigSource_Ads{
								Ads: &xdscore.AggregatedConfigSource{},
							},
							ResourceApiVersion: xdscore.ApiVersion_V3,
						},
						TypeUrls: []string{
							"type.googleapis.com/envoy.extensions.filters.http.grpc_json_transcoder.v3.GrpcJsonTranscoder",
						},
					},
				},
			},
			{
				Name: "envoy.filters.http.router",
				ConfigType: &xdshcm.HttpFilter_TypedConfig{
					TypedConfig: routerConfig,
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf(
			"marshal HTTP connection manager: %w",
			err,
		)
	}

	return resource, nil
}

func (a *adapter) buildGRPCConnectionManager() (*anypb.Any, error) {
	routerConfig, err := anypb.New(&xdrouter.Router{})
	if err != nil {
		return nil, fmt.Errorf("marshal router config: %w", err)
	}

	resource, err := anypb.New(&xdshcm.HttpConnectionManager{
		StatPrefix: "grpc",
		CodecType:  xdshcm.HttpConnectionManager_HTTP2,
		RouteSpecifier: &xdshcm.HttpConnectionManager_Rds{
			Rds: &xdshcm.Rds{
				ConfigSource: &xdscore.ConfigSource{
					ConfigSourceSpecifier: &xdscore.ConfigSource_Ads{
						Ads: &xdscore.AggregatedConfigSource{},
					},
					ResourceApiVersion: xdscore.ApiVersion_V3,
				},
				RouteConfigName: "grpc_routes",
			},
		},
		HttpFilters: []*xdshcm.HttpFilter{
			{
				Name: "envoy.filters.http.router",
				ConfigType: &xdshcm.HttpFilter_TypedConfig{
					TypedConfig: routerConfig,
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf(
			"marshal gRPC connection manager: %w",
			err,
		)
	}

	return resource, nil
}

func (a *adapter) buildHTTPRedirectConnectionManager() (*anypb.Any, error) {
	routerConfig, err := anypb.New(&xdrouter.Router{})
	if err != nil {
		return nil, fmt.Errorf("marshal router config: %w", err)
	}

	resource, err := anypb.New(&xdshcm.HttpConnectionManager{
		StatPrefix: "http_redirect",
		CodecType:  xdshcm.HttpConnectionManager_AUTO,
		RouteSpecifier: &xdshcm.HttpConnectionManager_RouteConfig{
			RouteConfig: &xdsroute.RouteConfiguration{
				Name: "http_redirect_routes",
				VirtualHosts: []*xdsroute.VirtualHost{
					{
						Name:    "http_redirect",
						Domains: []string{a.config.Domain},
						Routes: []*xdsroute.Route{
							{
								Match: &xdsroute.RouteMatch{
									PathSpecifier: &xdsroute.RouteMatch_Prefix{
										Prefix: "/",
									},
								},
								Action: &xdsroute.Route_Redirect{
									Redirect: &xdsroute.RedirectAction{
										SchemeRewriteSpecifier: &xdsroute.RedirectAction_HttpsRedirect{
											HttpsRedirect: true,
										},
										ResponseCode: xdsroute.RedirectAction_MOVED_PERMANENTLY,
									},
								},
							},
						},
					},
				},
			},
		},
		HttpFilters: []*xdshcm.HttpFilter{
			{
				Name: "envoy.filters.http.router",
				ConfigType: &xdshcm.HttpFilter_TypedConfig{
					TypedConfig: routerConfig,
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal HTTP connection manager: %w", err)
	}

	return resource, nil
}

func (a *adapter) buildHTTPListener(
	httpConnectionManager *anypb.Any,
) *xdlistener.Listener {
	return &xdlistener.Listener{
		Name: "http_listener",
		Address: &xdscore.Address{
			Address: &xdscore.Address_SocketAddress{
				SocketAddress: &xdscore.SocketAddress{
					Address: a.config.HTTP.Listener.Address,
					PortSpecifier: &xdscore.SocketAddress_PortValue{
						PortValue: a.config.HTTP.Listener.Port,
					},
				},
			},
		},
		FilterChains: []*xdlistener.FilterChain{
			{
				Filters: []*xdlistener.Filter{
					{
						Name: "envoy.filters.network.http_connection_manager",
						ConfigType: &xdlistener.Filter_TypedConfig{
							TypedConfig: httpConnectionManager,
						},
					},
				},
			},
		},
	}
}

func (a *adapter) buildGRPCListener(
	grpcConnectionManager *anypb.Any,
) *xdlistener.Listener {
	return &xdlistener.Listener{
		Name: "grpc_listener",
		Address: &xdscore.Address{
			Address: &xdscore.Address_SocketAddress{
				SocketAddress: &xdscore.SocketAddress{
					Protocol: xdscore.SocketAddress_TCP,
					Address:  a.config.GRPC.Listener.Address,
					PortSpecifier: &xdscore.SocketAddress_PortValue{
						PortValue: a.config.GRPC.Listener.Port,
					},
				},
			},
		},
		FilterChains: []*xdlistener.FilterChain{
			{
				Filters: []*xdlistener.Filter{
					{
						Name: "envoy.filters.network.http_connection_manager",
						ConfigType: &xdlistener.Filter_TypedConfig{
							TypedConfig: grpcConnectionManager,
						},
					},
				},
			},
		},
	}
}

func (a *adapter) buildHTTPSListener(
	httpConnectionManager *anypb.Any,
) (*xdlistener.Listener, error) {
	tlsTransportSocket, err := a.buildTLSTransportSocket()
	if err != nil {
		return nil, fmt.Errorf("build TLS transport socket: %w", err)
	}

	return &xdlistener.Listener{
		Name: "https_listener",
		Address: &xdscore.Address{
			Address: &xdscore.Address_SocketAddress{
				SocketAddress: &xdscore.SocketAddress{
					Protocol: xdscore.SocketAddress_TCP,
					Address:  a.config.HTTPS.Listener.Address,
					PortSpecifier: &xdscore.SocketAddress_PortValue{
						PortValue: a.config.HTTPS.Listener.Port,
					},
				},
			},
		},
		FilterChains: []*xdlistener.FilterChain{
			{
				TransportSocket: tlsTransportSocket,
				Filters: []*xdlistener.Filter{
					{
						Name: "envoy.filters.network.http_connection_manager",
						ConfigType: &xdlistener.Filter_TypedConfig{
							TypedConfig: httpConnectionManager,
						},
					},
				},
			},
		},
	}, nil
}

func (a *adapter) buildTLSTransportSocket() (*xdscore.TransportSocket, error) {
	tlsContext, err := anypb.New(&xdstls.DownstreamTlsContext{
		CommonTlsContext: &xdstls.CommonTlsContext{
			AlpnProtocols: []string{
				"h2",
				"http/1.1",
			},
			TlsParams: &xdstls.TlsParameters{
				TlsMinimumProtocolVersion: xdstls.TlsParameters_TLSv1_2,
			},
			TlsCertificates: []*xdstls.TlsCertificate{
				{
					CertificateChain: &xdscore.DataSource{
						Specifier: &xdscore.DataSource_Filename{
							Filename: a.config.TLS.CertFile,
						},
					},
					PrivateKey: &xdscore.DataSource{
						Specifier: &xdscore.DataSource_Filename{
							Filename: a.config.TLS.PrivateKeyFile,
						},
					},
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal downstream TLS context: %w", err)
	}

	return &xdscore.TransportSocket{
		Name: "envoy.transport_sockets.tls",
		ConfigType: &xdscore.TransportSocket_TypedConfig{
			TypedConfig: tlsContext,
		},
	}, nil
}

func (a *adapter) buildRoutes(
	instances []domain.Instance,
) ([]xdscachetypes.Resource, error) {
	httpRoutes, err := buildHTTPRoutes(instances)
	if err != nil {
		return nil, fmt.Errorf("build HTTP routes: %w", err)
	}

	grpcRoutes, err := buildGRPCRoutes(instances)
	if err != nil {
		return nil, fmt.Errorf("build gRPC routes: %w", err)
	}

	corsPolicy, err := anypb.New(&xdcors.CorsPolicy{
		AllowOriginStringMatch: []*xdsmatcher.StringMatcher{
			{
				MatchPattern: &xdsmatcher.StringMatcher_SafeRegex{
					SafeRegex: &xdsmatcher.RegexMatcher{
						Regex: a.config.HTTP.CORS.AllowOriginRegex,
					},
				},
			},
		},
		AllowMethods:  a.config.HTTP.CORS.AllowMethods,
		AllowHeaders:  a.config.HTTP.CORS.AllowHeaders,
		ExposeHeaders: a.config.HTTP.CORS.ExposeHeaders,
		MaxAge: strconv.FormatInt(
			int64(a.config.HTTP.CORS.MaxAge.Seconds()),
			10,
		),
	})
	if err != nil {
		return nil, fmt.Errorf("marshal CORS config: %w", err)
	}

	return []xdscachetypes.Resource{
		&xdsroute.RouteConfiguration{
			Name: "http_routes",
			TypedPerFilterConfig: map[string]*anypb.Any{
				"envoy.filters.http.cors": corsPolicy,
			},
			VirtualHosts: []*xdsroute.VirtualHost{
				{
					Name:    "http",
					Domains: []string{a.config.Domain},
					Routes:  httpRoutes,
				},
			},
		},
		&xdsroute.RouteConfiguration{
			Name: "grpc_routes",
			VirtualHosts: []*xdsroute.VirtualHost{
				{
					Name:    "grpc",
					Domains: []string{a.config.Domain},
					Routes:  grpcRoutes,
				},
			},
		},
	}, nil
}

func (a *adapter) buildClusters(
	instances []domain.Instance,
) ([]xdscachetypes.Resource, error) {
	clusters := make([]xdscachetypes.Resource, 0, len(instances))
	seen := make(map[string]struct{}, len(instances))

	for _, instance := range instances {
		if instance.Service.SystemFlag {
			continue
		}

		if _, ok := seen[instance.Service.Name]; ok {
			continue
		}

		seen[instance.Service.Name] = struct{}{}

		httpProtocolOptions, err := anypb.New(&xdhttp.HttpProtocolOptions{
			UpstreamProtocolOptions: &xdhttp.HttpProtocolOptions_ExplicitHttpConfig_{
				ExplicitHttpConfig: &xdhttp.HttpProtocolOptions_ExplicitHttpConfig{
					ProtocolConfig: &xdhttp.HttpProtocolOptions_ExplicitHttpConfig_Http2ProtocolOptions{
						Http2ProtocolOptions: &xdscore.Http2ProtocolOptions{},
					},
				},
			},
		})
		if err != nil {
			return nil, fmt.Errorf("marshal HTTP protocol options: %w", err)
		}

		clusters = append(clusters, &xdscluster.Cluster{
			Name:                 instance.Service.Name,
			ConnectTimeout:       durationpb.New(clusterConnectTimeout),
			ClusterDiscoveryType: &xdscluster.Cluster_Type{Type: xdscluster.Cluster_EDS},
			LbPolicy:             xdscluster.Cluster_ROUND_ROBIN,
			TypedExtensionProtocolOptions: map[string]*anypb.Any{
				"envoy.extensions.upstreams.http.v3.HttpProtocolOptions": httpProtocolOptions,
			},
			EdsClusterConfig: &xdscluster.Cluster_EdsClusterConfig{
				ServiceName: instance.Service.Name,
				EdsConfig: &xdscore.ConfigSource{
					ConfigSourceSpecifier: &xdscore.ConfigSource_Ads{
						Ads: &xdscore.AggregatedConfigSource{},
					},
					ResourceApiVersion: xdscore.ApiVersion_V3,
				},
			},
			HealthChecks: []*xdscore.HealthCheck{
				{
					// Maximum time Envoy waits for a health check response.
					// If the endpoint does not respond within this duration,
					// the health check is considered failed.
					Timeout: durationpb.New(a.config.HealthCheck.Timeout),

					// Time between consecutive health check attempts
					// for endpoints in a healthy state.
					Interval: durationpb.New(a.config.HealthCheck.Interval),

					// Random delay applied before the first health check
					// after an endpoint is added to the cluster.
					// Helps prevent all endpoints from being checked simultaneously.
					InitialJitter: durationpb.New(a.config.HealthCheck.InitialJitter),

					// Maximum additional delay, expressed as a percentage
					// of the configured interval, applied between health checks.
					// Helps distribute health check requests over time
					// and avoid synchronized checks across endpoints.
					IntervalJitterPercent: a.config.HealthCheck.IntervalJitterPercent,

					// Number of consecutive failed health checks required
					// before Envoy marks an endpoint as unhealthy
					// and removes it from load balancing.
					UnhealthyThreshold: wrapperspb.UInt32(a.config.HealthCheck.UnhealthyThreshold),

					// Number of consecutive successful health checks required
					// before Envoy marks an unhealthy endpoint as healthy
					// and makes it eligible for load balancing again.
					HealthyThreshold: wrapperspb.UInt32(a.config.HealthCheck.HealthyThreshold),

					// Determines whether Envoy reuses the connection
					// established for health checks between consecutive attempts.
					// When enabled, Envoy avoids creating a new connection
					// for every health check.
					ReuseConnection: wrapperspb.Bool(a.config.HealthCheck.ReuseConnection),

					// Health check interval used when the cluster has not
					// received any traffic since its creation.
					// Allows Envoy to monitor endpoints without generating
					// frequent health check requests for idle clusters.
					NoTrafficInterval: durationpb.New(a.config.HealthCheck.NoTrafficInterval),

					// Health check interval used for endpoints currently
					// marked as unhealthy.
					// A shorter interval allows Envoy to detect endpoint
					// recovery sooner.
					UnhealthyInterval: durationpb.New(a.config.HealthCheck.UnhealthyInterval),

					HealthChecker: &xdscore.HealthCheck_GrpcHealthCheck_{
						GrpcHealthCheck: &xdscore.HealthCheck_GrpcHealthCheck{
							// Empty service name requests the overall health
							// status of the gRPC server rather than the health
							// status of a specific application service.
							ServiceName: "",
						},
					},
				},
			},
		})
	}

	return clusters, nil
}

func (a *adapter) buildEndpoints(
	ctx context.Context,
	instances []domain.Instance,
) []xdscachetypes.Resource {
	serviceEndpoints := make(map[string][]*xdsendpoint.LbEndpoint)

	for _, instance := range instances {
		if instance.Service.SystemFlag {
			continue
		}

		if _, ok := serviceEndpoints[instance.Service.Name]; !ok {
			serviceEndpoints[instance.Service.Name] = nil
		}

		if instance.Status != domain.InstanceStatusActive {
			continue
		}

		var addresses []string

		if net.ParseIP(instance.Host) != nil {
			addresses = []string{instance.Host}
		} else {
			addrs, err := net.DefaultResolver.LookupHost(ctx, instance.Host)
			if err != nil {
				a.logger.ErrorContext(
					ctx,
					"failed to resolve instance host",
					slog.String("host", instance.Host),
					slog.Any("error", err),
				)

				continue
			}

			addresses = addrs
		}

		for _, addr := range addresses {
			serviceEndpoints[instance.Service.Name] = append(
				serviceEndpoints[instance.Service.Name],
				&xdsendpoint.LbEndpoint{
					HostIdentifier: &xdsendpoint.LbEndpoint_Endpoint{
						Endpoint: &xdsendpoint.Endpoint{
							Address: &xdscore.Address{
								Address: &xdscore.Address_SocketAddress{
									SocketAddress: &xdscore.SocketAddress{
										Address: addr,
										PortSpecifier: &xdscore.SocketAddress_PortValue{
											PortValue: instance.Port,
										},
									},
								},
							},
						},
					},
				},
			)
		}
	}

	assignments := make([]xdscachetypes.Resource, 0, len(serviceEndpoints))

	for serviceName, endpoints := range serviceEndpoints {
		assignments = append(assignments, &xdsendpoint.ClusterLoadAssignment{
			ClusterName: serviceName,
			Endpoints: []*xdsendpoint.LocalityLbEndpoints{
				{
					LbEndpoints: endpoints,
				},
			},
		})
	}

	return assignments
}

func (a *adapter) buildTranscoderConfig(
	instances []domain.Instance,
) ([]xdscachetypes.Resource, error) {
	files := make(map[string]*descriptorpb.FileDescriptorProto)
	descriptorFiles := make([]*descriptorpb.FileDescriptorProto, 0)
	services := make(map[string]struct{})
	seen := make(map[string]struct{}, len(instances))

	for _, instance := range instances {
		if instance.Service.SystemFlag {
			continue
		}

		serviceName := instance.Service.Name

		if _, ok := seen[serviceName]; ok {
			continue
		}

		raw := instance.Service.ServiceDescriptors
		if len(raw) == 0 {
			continue
		}

		seen[serviceName] = struct{}{}

		descriptorSet := new(descriptorpb.FileDescriptorSet)
		if err := proto.Unmarshal(raw, descriptorSet); err != nil {
			return nil, fmt.Errorf(
				"unmarshal descriptors for service %q: %w",
				serviceName,
				err,
			)
		}

		for _, file := range descriptorSet.GetFile() {
			name := file.GetName()

			if existing, ok := files[name]; ok {
				if !proto.Equal(existing, file) {
					return nil, fmt.Errorf(
						"conflicting descriptor file %q",
						name,
					)
				}
			} else {
				files[name] = file
				descriptorFiles = append(descriptorFiles, file)
			}

			for _, service := range file.GetService() {
				services[file.GetPackage()+"."+service.GetName()] = struct{}{}
			}
		}
	}

	descriptorBytes, err := proto.Marshal(
		&descriptorpb.FileDescriptorSet{
			File: descriptorFiles,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("marshal descriptor set: %w", err)
	}

	serviceNames := make([]string, 0, len(services))
	for name := range services {
		serviceNames = append(serviceNames, name)
	}

	slices.Sort(serviceNames)

	typedConfig, err := anypb.New(&xdstranscoder.GrpcJsonTranscoder{
		DescriptorSet: &xdstranscoder.GrpcJsonTranscoder_ProtoDescriptorBin{
			ProtoDescriptorBin: descriptorBytes,
		},
		Services: serviceNames,
		PrintOptions: &xdstranscoder.GrpcJsonTranscoder_PrintOptions{
			AddWhitespace:              a.config.Transcoder.AddWhitespace,
			AlwaysPrintPrimitiveFields: a.config.Transcoder.AlwaysPrintPrimitiveFields,
			AlwaysPrintEnumsAsInts:     false,
			PreserveProtoFieldNames:    a.config.Transcoder.PreserveProtoFieldNames,
		},
		ConvertGrpcStatus:            true,
		IgnoreUnknownQueryParameters: a.config.Transcoder.IgnoreUnknownQueryParameters,
		MatchIncomingRequestRoute:    true,
		MaxRequestBodySize: wrapperspb.UInt32(
			a.config.Transcoder.MaxRequestBodySize,
		),
		MaxResponseBodySize: wrapperspb.UInt32(
			a.config.Transcoder.MaxResponseBodySize,
		),
		RequestValidationOptions: &xdstranscoder.GrpcJsonTranscoder_RequestValidationOptions{
			RejectUnknownMethod:              true,
			RejectBindingBodyFieldCollisions: true,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal transcoder config: %w", err)
	}

	return []xdscachetypes.Resource{
		&xdscore.TypedExtensionConfig{
			Name:        "envoy.filters.http.grpc_json_transcoder",
			TypedConfig: typedConfig,
		},
	}, nil
}

func buildGRPCRoutes(
	instances []domain.Instance,
) ([]*xdsroute.Route, error) {
	serviceClusters := make(map[string]string)
	seenRuntimeServices := make(map[string]struct{}, len(instances))

	for _, instance := range instances {
		service := instance.Service

		if service.SystemFlag {
			continue
		}

		if service.Name == "" {
			return nil, errors.New("service name is empty")
		}

		if len(service.ServiceDescriptors) == 0 {
			continue
		}

		if _, exists := seenRuntimeServices[service.Name]; exists {
			continue
		}

		seenRuntimeServices[service.Name] = struct{}{}

		descriptorSet := new(descriptorpb.FileDescriptorSet)
		if err := proto.Unmarshal(service.ServiceDescriptors, descriptorSet); err != nil {
			return nil, fmt.Errorf(
				"unmarshal descriptors for service %q: %w",
				service.Name,
				err,
			)
		}

		for _, file := range descriptorSet.GetFile() {
			if file == nil {
				return nil, fmt.Errorf(
					"nil descriptor file for service %q",
					service.Name,
				)
			}

			for _, protoService := range file.GetService() {
				if protoService == nil {
					return nil, fmt.Errorf(
						"nil gRPC service in descriptor file %q",
						file.GetName(),
					)
				}

				protoServiceName := protoService.GetName()
				if protoServiceName == "" {
					return nil, fmt.Errorf(
						"empty gRPC service name in descriptor file %q",
						file.GetName(),
					)
				}

				serviceFullName := protoServiceName
				if file.GetPackage() != "" {
					serviceFullName = file.GetPackage() + "." + protoServiceName
				}

				if existingCluster, exists := serviceClusters[serviceFullName]; exists {
					if existingCluster != service.Name {
						return nil, fmt.Errorf(
							"gRPC service %q is assigned to multiple clusters: %q and %q",
							serviceFullName,
							existingCluster,
							service.Name,
						)
					}

					continue
				}

				serviceClusters[serviceFullName] = service.Name
			}
		}
	}

	serviceNames := make([]string, 0, len(serviceClusters))
	for serviceName := range serviceClusters {
		serviceNames = append(serviceNames, serviceName)
	}

	slices.Sort(serviceNames)

	routes := make([]*xdsroute.Route, 0, len(serviceNames))
	for _, serviceName := range serviceNames {
		routes = append(routes, &xdsroute.Route{
			Name: "grpc_" + serviceName,
			Match: &xdsroute.RouteMatch{
				PathSpecifier: &xdsroute.RouteMatch_Prefix{
					Prefix: "/" + serviceName + "/",
				},
			},
			Action: &xdsroute.Route_Route{
				Route: &xdsroute.RouteAction{
					ClusterSpecifier: &xdsroute.RouteAction_Cluster{
						Cluster: serviceClusters[serviceName],
					},
				},
			},
		})
	}

	return routes, nil
}

func buildHTTPRoutes(
	instances []domain.Instance,
) ([]*xdsroute.Route, error) {
	type serviceRoute struct {
		service string
		prefix  string
		cluster string
	}

	routes := make([]serviceRoute, 0)
	seenRuntimeServices := make(map[string]struct{}, len(instances))
	serviceClusters := make(map[string]string)

	for _, instance := range instances {
		service := instance.Service

		if service.SystemFlag {
			continue
		}

		if service.Name == "" {
			return nil, errors.New("service name is empty")
		}

		if len(service.ServiceDescriptors) == 0 {
			continue
		}

		if _, exists := seenRuntimeServices[service.Name]; exists {
			continue
		}

		seenRuntimeServices[service.Name] = struct{}{}

		descriptorSet := new(descriptorpb.FileDescriptorSet)
		if err := proto.Unmarshal(service.ServiceDescriptors, descriptorSet); err != nil {
			return nil, fmt.Errorf(
				"unmarshal descriptors for service %q: %w",
				service.Name,
				err,
			)
		}

		for _, file := range descriptorSet.GetFile() {
			if file == nil {
				return nil, fmt.Errorf(
					"nil descriptor file for service %q",
					service.Name,
				)
			}

			for _, protoService := range file.GetService() {
				if protoService == nil {
					return nil, fmt.Errorf(
						"nil gRPC service in descriptor file %q",
						file.GetName(),
					)
				}

				protoServiceName := protoService.GetName()
				if protoServiceName == "" {
					return nil, fmt.Errorf(
						"empty gRPC service name in descriptor file %q",
						file.GetName(),
					)
				}

				serviceFullName := protoServiceName
				if file.GetPackage() != "" {
					serviceFullName = file.GetPackage() + "." + protoServiceName
				}

				if existingCluster, exists := serviceClusters[serviceFullName]; exists {
					if existingCluster != service.Name {
						return nil, fmt.Errorf(
							"HTTP service %q is assigned to multiple clusters: %q and %q",
							serviceFullName,
							existingCluster,
							service.Name,
						)
					}

					continue
				}

				hasHTTPBindings := false

				for _, method := range protoService.GetMethod() {
					if method == nil {
						continue
					}

					options := method.GetOptions()
					if options != nil && proto.HasExtension(options, annotations.E_Http) {
						hasHTTPBindings = true
						break
					}
				}

				if !hasHTTPBindings {
					continue
				}

				options := protoService.GetOptions()
				if options == nil || !proto.HasExtension(
					options,
					controllercommonv1.E_HttpRoutingPrefix,
				) {
					return nil, fmt.Errorf(
						"gRPC service %q has HTTP bindings but no http_routing_prefix",
						serviceFullName,
					)
				}

				prefix, ok := proto.GetExtension(
					options,
					controllercommonv1.E_HttpRoutingPrefix,
				).(string)
				if !ok {
					return nil, fmt.Errorf(
						"http_routing_prefix for gRPC service %q is not a string",
						serviceFullName,
					)
				}

				serviceClusters[serviceFullName] = service.Name
				routes = append(routes, serviceRoute{
					service: serviceFullName,
					prefix:  prefix,
					cluster: service.Name,
				})
			}
		}
	}

	// Envoy evaluates routes in declaration order. Put the longest prefixes
	// first so a more specific service prefix wins over a broader one.
	slices.SortFunc(routes, func(left, right serviceRoute) int {
		if len(left.prefix) != len(right.prefix) {
			return len(right.prefix) - len(left.prefix)
		}

		if left.prefix != right.prefix {
			return strings.Compare(left.prefix, right.prefix)
		}

		return strings.Compare(left.service, right.service)
	})

	envoyRoutes := make([]*xdsroute.Route, 0, len(routes))
	for _, serviceRoute := range routes {
		envoyRoutes = append(envoyRoutes, &xdsroute.Route{
			Name: "http_" + serviceRoute.service,
			Match: &xdsroute.RouteMatch{
				PathSpecifier: &xdsroute.RouteMatch_PathSeparatedPrefix{
					PathSeparatedPrefix: serviceRoute.prefix,
				},
			},
			Action: &xdsroute.Route_Route{
				Route: &xdsroute.RouteAction{
					ClusterSpecifier: &xdsroute.RouteAction_Cluster{
						Cluster: serviceRoute.cluster,
					},
				},
			},
		})
	}

	return envoyRoutes, nil
}
