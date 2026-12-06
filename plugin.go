package centrifuge

import (
	"context"
	stderr "errors"
	"log/slog"
	"net"
	"sync"
	"time"

	centrifugov1 "github.com/roadrunner-server/api-go/v6/centrifugo/proxy/v1"
	"github.com/roadrunner-server/errors"
	"github.com/roadrunner-server/pool/v2/payload"
	"github.com/roadrunner-server/pool/v2/pool"
	staticPool "github.com/roadrunner-server/pool/v2/pool/static_pool"
	"github.com/roadrunner-server/pool/v2/state/process"
	"github.com/roadrunner-server/pool/v2/worker"
	"github.com/roadrunner-server/tcplisten"
	"google.golang.org/grpc"
)

const (
	name string = "centrifuge"

	RRMode           = "RR_MODE"
	RRModeCentrifuge = "centrifuge"
)

type Configurer interface {
	// UnmarshalKey takes a single key and unmarshal it into a Struct.
	UnmarshalKey(name string, out any) error
	// Has checks if a config section exists.
	Has(name string) bool
}

type Pool interface {
	// Workers return workers' list associated with the pool.
	Workers() (workers []*worker.Process)
	// RemoveWorker removes worker from the pool.
	RemoveWorker(ctx context.Context) error
	// AddWorker adds worker to the pool.
	AddWorker() error
	// Exec payload
	Exec(ctx context.Context, p *payload.Payload, stopCh chan struct{}) (chan *staticPool.PExec, error)
	// Reset kills all workers inside the watcher and replaces with new
	Reset(ctx context.Context) error
	// Destroy the underlying stack (but let them complete the task).
	Destroy(ctx context.Context)
}

type Logger interface {
	NamedLogger(name string) *slog.Logger
}

// Server creates workers for the application.
type Server interface {
	NewPool(ctx context.Context, cfg *pool.Config, env map[string]string, _ *slog.Logger) (*staticPool.Pool, error)
}

type Plugin struct {
	mu  sync.RWMutex
	cfg *Config

	log    *slog.Logger
	server Server

	// proxy server
	gRPCServer    *grpc.Server
	listeners     []net.Listener
	stopped       bool
	client        *client
	statsExporter *StatsExporter

	pool Pool
}

func (p *Plugin) Init(cfg Configurer, log Logger, server Server) error {
	const op = errors.Op("centrifuge_plugin_init")
	if !cfg.Has(name) {
		return errors.E(op, errors.Disabled)
	}

	err := cfg.UnmarshalKey(name, &p.cfg)
	if err != nil {
		return errors.E(op, err)
	}

	err = p.cfg.InitDefaults()
	if err != nil {
		return err
	}

	p.log = log.NamedLogger(name)
	p.server = server
	// nosemgrep: go.grpc.security.grpc-server-insecure-connection.grpc-server-insecure-connection
	p.gRPCServer = grpc.NewServer()
	p.client = newClient(p.cfg.GrpcAPIAddress, p.cfg.TLS, p.log, p.cfg.UseCompressor)
	p.statsExporter = newWorkersExporter(p)

	return nil
}

func (p *Plugin) Serve() chan error {
	errCh := make(chan error, 1)

	const op = errors.Op("centrifuge_serve")

	p.mu.Lock()
	defer p.mu.Unlock()

	pl, err := p.server.NewPool(context.Background(), p.cfg.Pool, map[string]string{RRMode: RRModeCentrifuge}, nil)
	if err != nil {
		errCh <- err

		return errCh
	}
	p.pool = pl

	listeners, err := tcplisten.CreateListenersWithOptions(p.cfg.ProxyAddress.Slice(), p.cfg.ProxySocket)
	if err != nil {
		errCh <- errors.E(op, err)

		return errCh
	}
	if p.stopped {
		closeListeners(listeners)
		return errCh
	}
	p.listeners = listeners

	centrifugov1.RegisterCentrifugoProxyServer(p.gRPCServer, &Proxy{
		log: p.log,
		pw:  newPoolMuWrapper(p.pool, &p.mu),
	})

	go p.serveListeners(listeners)

	err = p.client.connect()
	if err != nil {
		p.gRPCServer.Stop()
		closeListeners(listeners)
		p.listeners = nil
		errCh <- err

		return errCh
	}

	return errCh
}

func (p *Plugin) serveListeners(listeners []net.Listener) {
	var wg sync.WaitGroup
	for _, l := range listeners {
		wg.Go(func() {
			errL := p.gRPCServer.Serve(l)
			if errL != nil {
				if stderr.Is(errL, grpc.ErrServerStopped) {
					return
				}

				p.log.Error("grpc proxy error", "error", errL)
			}
		})
	}
	wg.Wait()
	p.log.Info("grpc proxy stopped")
}

func closeListeners(listeners []net.Listener) {
	for _, l := range listeners {
		_ = l.Close()
	}
}

func (p *Plugin) Stop(ctx context.Context) error {
	stCh := make(chan struct{}, 1)
	go func() {
		p.mu.Lock()
		p.stopped = true
		p.gRPCServer.GracefulStop()
		closeListeners(p.listeners)
		p.listeners = nil
		if p.pool != nil {
			p.pool.Destroy(ctx)
		}
		p.mu.Unlock()
		stCh <- struct{}{}
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-stCh:
		return nil
	}
}

// Workers returns slice with the process states for the workers
func (p *Plugin) Workers() []*process.State {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.pool == nil {
		return nil
	}

	workers := p.pool.Workers()
	if workers == nil {
		return nil
	}

	ps := make([]*process.State, 0, len(workers))

	for _, w := range workers {
		state, err := process.WorkerProcessState(w)
		if err != nil {
			return nil
		}

		ps = append(ps, state)
	}

	return ps
}

// Reset destroys the old pool and replaces it with new one, waiting for old pool to die
func (p *Plugin) Reset() error {
	const op = errors.Op("centrifuge_plugin_reset")

	p.log.Info("reset signal was received")

	ctxTout, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	if p.pool == nil {
		p.log.Info("pool is nil, nothing to reset")

		return nil
	}

	err := p.pool.Reset(ctxTout)
	if err != nil {
		return errors.E(op, err)
	}

	p.log.Info("plugin was successfully reset")

	return nil
}

func (p *Plugin) Name() string {
	return name
}

func (p *Plugin) RPC() any {
	return &rpc{
		client: p.client,
		log:    p.log,
	}
}
