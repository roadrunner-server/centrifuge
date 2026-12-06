//go:build linux || darwin || freebsd

package centrifugo

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	centrifugov1 "github.com/roadrunner-server/api-go/v6/centrifugo/proxy/v1"
	"github.com/roadrunner-server/centrifuge/v6"
	"github.com/roadrunner-server/config/v6"
	"github.com/roadrunner-server/endure/v2"
	"github.com/roadrunner-server/logger/v6"
	"github.com/roadrunner-server/server/v6"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestMultiAddressProxyServe(t *testing.T) {
	worker, err := filepath.Abs("php_test_files/centrifuge_connect.php")
	require.NoError(t, err)

	dir, err := os.MkdirTemp("/tmp", "rr-centrifuge-multi-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	lnProbe, err := new(net.ListenConfig).Listen(t.Context(), "tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	addr4 := lnProbe.Addr().String()
	require.NoError(t, lnProbe.Close())

	sockPath := filepath.Join(dir, "proxy.sock")
	proxyAddrs := []string{"tcp://" + addr4, "unix://" + sockPath}
	var addr6 string
	if ln6, err6 := new(net.ListenConfig).Listen(t.Context(), "tcp6", "[::1]:0"); err6 == nil {
		addr6 = ln6.Addr().String()
		_ = ln6.Close()
		proxyAddrs = append(proxyAddrs, "tcp://"+addr6)
	}

	var addrYAML string
	for _, a := range proxyAddrs {
		addrYAML += fmt.Sprintf("    - %q\n", a)
	}

	cfgPath := filepath.Join(t.TempDir(), ".rr.yaml")
	yaml := fmt.Sprintf(`version: "3"
server:
  command: [php, %q]
  relay: pipes
centrifuge:
  proxy_address:
%s  proxy_socket:
    mode: "0660"
  pool:
    num_workers: 1
    destroy_timeout: 5s
`, worker, addrYAML)
	require.NoError(t, os.WriteFile(cfgPath, []byte(yaml), 0o600))

	cont := endure.New(slog.LevelError)
	require.NoError(t, cont.RegisterAll(
		&config.Plugin{Path: cfgPath},
		&logger.Plugin{},
		&server.Plugin{},
		&centrifuge.Plugin{},
	))
	require.NoError(t, cont.Init())
	errCh, err := cont.Serve()
	require.NoError(t, err)
	stop := sync.OnceValue(cont.Stop)
	t.Cleanup(func() { require.NoError(t, stop()) })

	targets := []struct {
		network string
		addr    string
	}{
		{network: "tcp", addr: addr4},
		{network: "unix", addr: sockPath},
	}
	if addr6 != "" {
		targets = append(targets, struct {
			network string
			addr    string
		}{network: "tcp", addr: addr6})
	}

	for _, target := range targets {
		conn, dialErr := grpc.NewClient("passthrough:///proxy", grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
				return new(net.Dialer).DialContext(ctx, target.network, target.addr)
			}))
		require.NoError(t, dialErr)

		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		resp, rpcErr := centrifugov1.NewCentrifugoProxyClient(conn).Connect(ctx, &centrifugov1.ConnectRequest{Client: "multi-test"}, grpc.WaitForReady(true))
		cancel()
		_ = conn.Close()
		require.NoError(t, rpcErr)
		require.Nil(t, resp.GetError())
		require.Equal(t, "ca94a2db-b5e8-4551-986b-5bad3e871fd1", resp.GetResult().GetUser())
	}

	info, err := os.Stat(sockPath)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o660), info.Mode().Perm())

	require.NoError(t, stop())
	select {
	case result := <-errCh:
		t.Fatalf("serve error: %v", result)
	default:
	}
	_, err = os.Stat(sockPath)
	require.ErrorIs(t, err, os.ErrNotExist)
}
