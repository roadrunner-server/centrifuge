package centrifuge

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/roadrunner-server/tcplisten"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGrpcConfig(t *testing.T) {
	cfg := &Config{GrpcAPIAddress: "tcp://foo.bar"}
	err := cfg.InitDefaults()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "foo.bar", cfg.GrpcAPIAddress)
}

func TestGrpcConfig1(t *testing.T) {
	cfg := &Config{GrpcAPIAddress: "foo.bar"}
	err := cfg.InitDefaults()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "foo.bar", cfg.GrpcAPIAddress)
}

func TestGrpcConfig2(t *testing.T) {
	cfg := &Config{GrpcAPIAddress: "tcp:/foo.bar"}
	err := cfg.InitDefaults()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "tcp:/foo.bar", cfg.GrpcAPIAddress)
}

// TestGrpcConfigShortPrefix guards the off-by-one fixed by strings.CutPrefix:
// "tcp://x" is exactly 7 chars, which the old `len > 7 && addr[0:6] == "tcp://"`
// check skipped, leaving the scheme in place.
func TestGrpcConfigShortPrefix(t *testing.T) {
	cfg := &Config{GrpcAPIAddress: "tcp://x"}
	require.NoError(t, cfg.InitDefaults())

	assert.Equal(t, "x", cfg.GrpcAPIAddress)
}

func TestConfigDefaults(t *testing.T) {
	cfg := &Config{}
	require.NoError(t, cfg.InitDefaults())

	assert.Equal(t, "127.0.0.1:10000", cfg.GrpcAPIAddress)
	assert.Equal(t, tcplisten.NewAddresses("tcp://127.0.0.1:30000"), cfg.ProxyAddress)
	assert.Nil(t, cfg.ProxySocket)
	assert.Equal(t, "roadrunner", cfg.Name)
	assert.Equal(t, "1.0.0", cfg.Version)
	assert.NotNil(t, cfg.Pool)
}

func TestConfigUnixProxyDefaults(t *testing.T) {
	cfg := &Config{ProxyAddress: tcplisten.NewAddresses("unix://proxy.sock")}
	require.NoError(t, cfg.InitDefaults())
	require.Nil(t, cfg.ProxySocket)
	require.Equal(t, "127.0.0.1:10000", cfg.GrpcAPIAddress)
}

func TestConfigProxySocketInvalid(t *testing.T) {
	for _, tc := range []struct {
		name  string
		addrs []string
		mode  string
	}{
		{name: "default TCP"},
		{name: "TCP", addrs: []string{"127.0.0.1:0"}},
		{name: "TCP scheme", addrs: []string{"tcp://127.0.0.1:0"}, mode: "0600"},
		{name: "empty UNIX path", addrs: []string{"unix://"}},
		{name: "invalid mode", addrs: []string{"unix://test.sock"}, mode: "600"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{
				ProxyAddress:   tcplisten.NewAddresses(tc.addrs...),
				ProxySocket:    &tcplisten.UnixSocketOptions{Mode: tc.mode},
				GrpcAPIAddress: "unix://outbound.sock",
				TLS:            &TLS{Key: "missing.key", Cert: "missing.cert"},
			}
			require.ErrorContains(t, cfg.InitDefaults(), "centrifuge.proxy_socket")
		})
	}
}

func TestConfigProxyAddressMultiple(t *testing.T) {
	multi := &Config{
		ProxyAddress: tcplisten.NewAddresses("tcp://127.0.0.1:30000", "unix:///tmp/centrifuge.sock"),
		ProxySocket:  &tcplisten.UnixSocketOptions{Mode: "0660"},
	}
	require.NoError(t, multi.InitDefaults())

	dup := &Config{
		ProxyAddress: tcplisten.NewAddresses("tcp://127.0.0.1:30000", "127.0.0.1:30000"),
	}
	require.ErrorContains(t, dup.InitDefaults(), "duplicate listen address")
}

func TestConfigTLSMissingKey(t *testing.T) {
	dir := t.TempDir()
	cfg := &Config{TLS: &TLS{
		Key:  filepath.Join(dir, "absent.key"),
		Cert: filepath.Join(dir, "absent.cert"),
	}}

	err := cfg.InitDefaults()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "key file")
	assert.Contains(t, err.Error(), "does not exists")
}

func TestConfigTLSMissingCert(t *testing.T) {
	dir := t.TempDir()
	key := filepath.Join(dir, "tls.key")
	require.NoError(t, os.WriteFile(key, []byte("x"), 0o600))

	cfg := &Config{TLS: &TLS{Key: key, Cert: filepath.Join(dir, "absent.cert")}}

	err := cfg.InitDefaults()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cert file")
	assert.Contains(t, err.Error(), "does not exists")
}

func TestConfigTLSValid(t *testing.T) {
	dir := t.TempDir()
	key := filepath.Join(dir, "tls.key")
	cert := filepath.Join(dir, "tls.cert")
	require.NoError(t, os.WriteFile(key, []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(cert, []byte("x"), 0o600))

	cfg := &Config{TLS: &TLS{Key: key, Cert: cert}}

	require.NoError(t, cfg.InitDefaults())
}
