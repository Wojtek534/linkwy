// Package server starts and stops Linkwy's HTTP server for the commands that run it: linkwy and the desktop app.
package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/wojtek534/linkwy/app/config"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/handlers"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	// No request may hold a connection for ever: its headers, its whole body and its answer each have a time.
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 60 * time.Second
	idleTimeout       = 2 * time.Minute
	shutdownTimeout   = 10 * time.Second // how long a stop waits for the requests being answered

	loopback = "127.0.0.1"
)

// Server is Linkwy as it runs: the container, and the HTTP server that answers on its address.
type Server struct {
	container    *services.Container
	http         *http.Server
	failed       chan error
	backupCancel context.CancelFunc
	backupDone   chan struct{}
}

// Start builds the container, takes the address and begins to answer requests and to run the tasks. It fails
// when the program cannot start or the address is taken, and then leaves nothing open.
func Start(ctx context.Context, version string, middleware ...func(http.Handler) http.Handler) (*Server, error) {
	return start(ctx, version, func(ctx context.Context, c *services.Container, now time.Time) error {
		if err := c.RunAccountRetention(ctx, now); err != nil && !errors.Is(err, context.Canceled) {
			logx.Warn("startup account retention failed", "error", err)
		}
		return c.Backups.Run(ctx, now)
	}, middleware...)
}

func start(ctx context.Context, version string, backup func(context.Context, *services.Container, time.Time) error, middleware ...func(http.Handler) http.Handler) (s *Server, err error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	address := cfg.Address()
	var listen net.ListenConfig
	listener, err := listen.Listen(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("listening on %s: %w", address, err)
	}
	defer func() {
		if err != nil {
			_ = listener.Close()
		}
	}()
	c, err := services.NewContainer(ctx, version)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, c.Shutdown(ctx))
		}
	}()
	router, err := handlers.NewRouter(c) //nolint:contextcheck // Each HTTP handler uses the context of its incoming request.
	if err != nil {
		return nil, err
	}
	var handler http.Handler = router
	for _, wrap := range slices.Backward(middleware) {
		handler = wrap(handler)
	}

	s = &Server{
		container: c,
		http: &http.Server{
			Handler:           handler,
			ReadHeaderTimeout: readHeaderTimeout,
			ReadTimeout:       readTimeout,
			WriteTimeout:      writeTimeout,
			IdleTimeout:       idleTimeout,
		},
		failed: make(chan error, 1),
	}
	c.Tasks.Start(context.WithoutCancel(ctx)) // the tasks end at Stop, never with the caller's context
	go func() {                               // ends when Stop shuts the server down, or when it can no longer answer
		if serveErr := s.http.Serve(listener); !errors.Is(serveErr, http.ErrServerClosed) {
			s.failed <- fmt.Errorf("serving on %s: %w", address, serveErr)
		}
	}()
	logx.Info("linkwy is listening", "address", address)
	s.startBackup(context.WithoutCancel(ctx), func(ctx context.Context, now time.Time) error { return backup(ctx, c, now) })
	return s, nil
}

// startBackup owns the startup catch-up until Stop cancels it and waits for it to finish.
func (s *Server) startBackup(ctx context.Context, run func(context.Context, time.Time) error) {
	backupCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	s.backupCancel, s.backupDone = cancel, make(chan struct{})
	go func() {
		defer close(s.backupDone)
		defer cancel()
		if err := run(backupCtx, time.Now()); err != nil && !errors.Is(err, context.Canceled) {
			logx.Warn("the startup backup failed", "error", err)
		}
	}()
}

// URL returns the address a program on this computer reaches Linkwy at: the loopback address and the port.
func (s *Server) URL() string {
	return "http://" + net.JoinHostPort(loopback, strconv.Itoa(s.container.Config.Port()))
}

// DataDir returns the folder Linkwy keeps its data in.
func (s *Server) DataDir() string {
	return s.container.DataDir
}

// SetBackupFolder remembers the native picker's checked path for the desktop's local account.
func (s *Server) SetBackupFolder(ctx context.Context, dir string) error {
	c := s.container
	if c.Config.Edition != domain.EditionDesktop || c.LocalUser == nil {
		return errors.New("the backup folder picker is desktop-only")
	}
	sent := domain.BackupFolderParams{Dir: dir}
	if err := sent.Clean(); err != nil {
		return err
	}
	if err := c.Backups.CheckFolder(sent.Dir); err != nil {
		return err
	}
	return c.Repository.UserSettingRepository.SetBackupDir(ctx, c.LocalUser.ID, sent.Dir)
}

// BackUpNow writes the desktop account's backup using its checked folder.
func (s *Server) BackUpNow(ctx context.Context) error {
	c := s.container
	if c.Config.Edition != domain.EditionDesktop || c.LocalUser == nil {
		return errors.New("desktop backup unavailable")
	}
	return c.Backups.BackUpNow(ctx, c.LocalUser.ID)
}

// Failed returns the channel that carries the error of a server that stopped answering on its own.
func (s *Server) Failed() <-chan error {
	return s.failed
}

// Stop lets the requests being answered end, then stops the tasks and closes what Start opened. It runs to its
// end even when ctx is already cancelled, as it is after the signal that asked for the stop.
func (s *Server) Stop(ctx context.Context) error {
	logx.Info("linkwy is stopping")
	if s.backupCancel != nil {
		s.backupCancel()
		<-s.backupDone
	}
	stopping, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	var err error
	if shutdownErr := s.http.Shutdown(stopping); shutdownErr != nil {
		err = fmt.Errorf("stopping the server: %w", shutdownErr)
	}
	return errors.Join(err, s.container.Shutdown(ctx))
}

// DesktopPreferences returns the local account's two OS service switches.
func (s *Server) DesktopPreferences(ctx context.Context) (login, updates bool, err error) {
	c := s.container
	setting, err := c.Repository.UserSettingRepository.GetUserSetting(ctx, c.LocalUser.ID)
	if err != nil {
		return false, false, err
	}
	return setting.StartAtLogin, setting.CheckUpdates, nil
}

// SetDesktopPreferences records an accepted change from the native window.
func (s *Server) SetDesktopPreferences(ctx context.Context, login, updates bool) error {
	c := s.container
	setting, err := c.Repository.UserSettingRepository.GetUserSetting(ctx, c.LocalUser.ID)
	if err != nil {
		return err
	}
	return c.ORM.UserSetting.UpdateOne(setting).SetStartAtLogin(login).SetCheckUpdates(updates).Exec(ctx)
}
