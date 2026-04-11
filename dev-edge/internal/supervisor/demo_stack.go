package supervisor

import (
	"context"
	"time"

	demoapi "dev-edge/internal/demo/api"
	demoauth "dev-edge/internal/demo/auth"
	demoweb "dev-edge/internal/demo/web"
)

// ProcessState describes one managed process inside the console session.
type ProcessState struct {
	Name  string
	State State
}

// DemoStack manages the bundled demo services plus the Dev Edge gateway.
type DemoStack struct {
	web     *HTTPService
	api     *HTTPService
	auth    *HTTPService
	gateway *Gateway
}

// NewDemoStack creates a managed in-process stack for the bundled demo.
func NewDemoStack(configPath string, logf func(level string, message string)) *DemoStack {
	return &DemoStack{
		web:     NewHTTPService("demo-web", "127.0.0.1:3000", demoweb.NewHandler, logf),
		api:     NewHTTPService("demo-api", "127.0.0.1:3001", demoapi.NewHandler, logf),
		auth:    NewHTTPService("demo-auth", "127.0.0.1:3002", demoauth.NewHandler, logf),
		gateway: NewGateway(configPath, logf),
	}
}

// Processes returns the current process states in a stable order.
func (s *DemoStack) Processes() []ProcessState {
	return []ProcessState{
		{Name: s.web.Name(), State: s.web.State()},
		{Name: s.api.Name(), State: s.api.State()},
		{Name: s.auth.Name(), State: s.auth.State()},
		{Name: "dev-edge", State: s.gateway.State()},
	}
}

// Start brings up the demo upstreams and then the gateway.
func (s *DemoStack) Start() error {
	started := make([]managedService, 0, 4)
	for _, service := range []managedService{s.web, s.api, s.auth, s.gateway} {
		if err := service.Start(); err != nil {
			s.stopStarted(started)
			return err
		}
		started = append(started, service)
	}

	return nil
}

// Stop stops the demo gateway and upstreams in reverse order.
func (s *DemoStack) Stop(ctx context.Context) error {
	var stopErr error
	for _, service := range []stoppable{s.gateway, s.auth, s.api, s.web} {
		if err := service.Stop(ctx); err != nil && stopErr == nil {
			stopErr = err
		}
	}

	return stopErr
}

// Restart stops and then starts the demo stack again.
func (s *DemoStack) Restart(ctx context.Context) error {
	_ = s.Stop(ctx)
	return s.Start()
}

// Close stops the stack if any service is still running.
func (s *DemoStack) Close(ctx context.Context) error {
	var closeErr error
	for _, service := range []closable{s.gateway, s.auth, s.api, s.web} {
		if err := service.Close(ctx); err != nil && closeErr == nil {
			closeErr = err
		}
	}

	return closeErr
}

func (s *DemoStack) stopStarted(started []managedService) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for i := len(started) - 1; i >= 0; i-- {
		if err := started[i].Stop(ctx); err != nil {
			return
		}
	}
}

type startable interface {
	Start() error
}

type stoppable interface {
	Stop(ctx context.Context) error
}

type closable interface {
	Close(ctx context.Context) error
}

type managedService interface {
	startable
	stoppable
}
