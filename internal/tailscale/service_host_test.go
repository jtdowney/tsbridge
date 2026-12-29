package tailscale_test

import (
	"errors"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tailscale.com/tsnet"

	"github.com/jtdowney/tsbridge/internal/config"
	"github.com/jtdowney/tsbridge/internal/tailscale"
	tsnetpkg "github.com/jtdowney/tsbridge/internal/tsnet"
)

// serviceHostFixture records the nodes a Server creates and the Tailscale
// Services it advertises on them.
type serviceHostFixture struct {
	nodes      []*tsnetpkg.MockTSNetServer
	advertised map[string]tsnet.ServiceMode
	closed     int
	listenErr  error
}

func newServiceHostServer(t *testing.T, fixture *serviceHostFixture) *tailscale.Server {
	t.Helper()
	fixture.advertised = map[string]tsnet.ServiceMode{}

	factory := func(string) tsnetpkg.TSNetServer {
		node := tsnetpkg.NewMockTSNetServer()
		node.ListenSvcFunc = func(name string, mode tsnet.ServiceMode) (net.Listener, error) {
			if fixture.listenErr != nil {
				return nil, fixture.listenErr
			}
			fixture.advertised[name] = mode
			return net.Listen("tcp", "127.0.0.1:0")
		}
		node.CloseFunc = func() error {
			fixture.closed++
			return nil
		}
		fixture.nodes = append(fixture.nodes, node)
		return node
	}

	server, err := tailscale.NewServerWithFactory(config.Tailscale{
		AuthKey:     "test-key",
		StateDir:    t.TempDir(),
		DefaultTags: []string{"tag:tsbridge"},
		ServiceHost: "tsbridge",
	}, factory)
	require.NoError(t, err)
	return server
}

func TestListen_ServiceHost(t *testing.T) {
	fixture := &serviceHostFixture{}
	server := newServiceHostServer(t, fixture)

	services := []config.Service{
		{Name: "plain", TLSMode: config.TLSModeOff},
		{Name: "secure", TLSMode: config.TLSModeAuto},
		{Name: "custom", TLSMode: config.TLSModeOff, ListenAddr: ":8080"},
	}
	for _, svc := range services {
		listener, err := server.Listen(svc, svc.TLSMode, false)
		require.NoError(t, err)
		t.Cleanup(func() { _ = listener.Close() })
	}

	require.Len(t, fixture.nodes, 1, "all services must share one node")
	assert.Equal(t, "tsbridge", fixture.nodes[0].Hostname)
	assert.Equal(t, "test-key", fixture.nodes[0].AuthKey)

	assert.Equal(t, map[string]tsnet.ServiceMode{
		"svc:plain":  tsnet.ServiceModeHTTP{Port: 80},
		"svc:secure": tsnet.ServiceModeHTTP{Port: 443, HTTPS: true},
		"svc:custom": tsnet.ServiceModeHTTP{Port: 8080},
	}, fixture.advertised)

	assert.Nil(t, server.GetServiceServer("plain"), "services have no node of their own")

	// Removing one service must leave the shared host running.
	require.NoError(t, server.CloseService("plain"))
	assert.Equal(t, 0, fixture.closed)

	require.NoError(t, server.Close())
	assert.Equal(t, 1, fixture.closed)
}

func TestListen_ServiceHostAdvertiseFailure(t *testing.T) {
	fixture := &serviceHostFixture{listenErr: errors.New("service hosts must be tagged nodes")}
	server := newServiceHostServer(t, fixture)

	_, err := server.Listen(config.Service{Name: "app"}, config.TLSModeOff, false)
	require.ErrorContains(t, err, `advertising Tailscale Service "svc:app"`)
	require.ErrorContains(t, err, "service hosts must be tagged nodes")
}

func TestListen_ServiceHostInvalidTLSMode(t *testing.T) {
	fixture := &serviceHostFixture{}
	server := newServiceHostServer(t, fixture)

	_, err := server.Listen(config.Service{Name: "app"}, "bogus", false)
	require.ErrorContains(t, err, "invalid TLS mode")
	assert.Empty(t, fixture.nodes, "no node should start for an invalid service")
}
