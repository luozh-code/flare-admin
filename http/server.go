package http

import (
	"context"
	"errors"
	"flare-admin/config/common"
	"flare-admin/service"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var (
	Svc *service.Service
)

type FlareHttpServerConfig struct {
	Host string
	Port int
}

func NewFlareHttpServerConfigFromGlobalConfig(config *common.Config) *FlareHttpServerConfig {
	return &FlareHttpServerConfig{
		Host: config.Server.Host,
		Port: config.Server.Port,
	}
}

type FlareHttpServer struct {
	engine       *gin.Engine
	ServerConfig *FlareHttpServerConfig
}

func NewFlareHttpServer(config *common.Config) (*FlareHttpServer, error) {
	server := gin.New()
	server.Use(gin.Recovery())

	flareHttpServer := &FlareHttpServer{
		engine:       server,
		ServerConfig: NewFlareHttpServerConfigFromGlobalConfig(config),
	}
	err := flareHttpServer.RegisterRoute()
	if err != nil {
		logrus.Errorf("[NewFlareHttpServer] - [New] - failed to register route: %v", err)
		return nil, err
	}
	return flareHttpServer, nil
}

// Run 阻塞现成直到接收到signal
func (s *FlareHttpServer) Run() error {
	addr := fmt.Sprintf("%s:%d", s.ServerConfig.Host, s.ServerConfig.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: s.engine,
	}
	Svc = service.Svc
	go func() {
		if err := srv.ListenAndServe(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				logrus.Fatal("[FlareHttpServer] - [Run] - failed to start server: ", err)
			}
		}
	}()

	stopCh := make(chan os.Signal)
	signal.Notify(stopCh, syscall.SIGINT, syscall.SIGTERM)
	<-stopCh

	// gracefully shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logrus.Fatal("[FlareHttpServer] - [Run] - failed to shutdown server: ", err)
	}
	logrus.Infof("[FlareHttpServer] - [Run] - server shutdown gracefully")
	return nil
}
