package plugin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/UpCloudLtd/upcloud-csi/internal/controller"
	"github.com/UpCloudLtd/upcloud-csi/internal/filesystem"
	"github.com/UpCloudLtd/upcloud-csi/internal/identity"
	"github.com/UpCloudLtd/upcloud-csi/internal/logger"
	"github.com/UpCloudLtd/upcloud-csi/internal/node"
	"github.com/UpCloudLtd/upcloud-csi/internal/plugin/config"
	"github.com/UpCloudLtd/upcloud-csi/internal/server"
	"github.com/UpCloudLtd/upcloud-csi/internal/service"
	"github.com/sirupsen/logrus"
)

func Run(c config.Config) error {
	l := logger.New(c.LogLevel).WithField(logger.HostKey, hostname())
	healthServer, err := server.NewHealthServer(c.HealtServerAddress, l)
	if err != nil {
		return err
	}

	pluginServer, err := newPluginServer(c, l)
	if err != nil {
		return err
	}
	return server.Run(pluginServer, healthServer)
}

func newPluginServer(c config.Config, l *logrus.Entry) (*server.PluginServer, error) {
	var srv *server.PluginServer
	var err error
	if c.Filesystem == nil {
		c.Filesystem, err = filesystem.NewLinuxFilesystem(c.FilesystemTypes, l)
		if err != nil {
			return nil, err
		}
	}
	switch c.Mode {
	case config.DriverModeController:
		if err := validateControllerConfig(c); err != nil {
			return srv, err
		}
		if srv, err = newControllerPluginServer(c, l); err != nil {
			return srv, err
		}
	case config.DriverModeNode:
		if srv, err = newNodePluginServer(c, l); err != nil {
			return srv, err
		}
	case config.DriverModeMonolith:
		if err := validateControllerConfig(c); err != nil {
			return srv, err
		}
		if srv, err = newMonolithPluginServer(c, l); err != nil {
			return srv, err
		}
	default:
		return srv, fmt.Errorf("unknow driver mode '%s'", c.Mode)
	}
	return srv, nil
}

func newNodePluginServer(c config.Config, l *logrus.Entry) (*server.PluginServer, error) {
	l = l.WithField(logger.NodeIDKey, c.NodeHost)
	if c.Zone == "" {
		// node mode has no API credentials: ask the local UpCloud metadata service
		// which zone this server is in, so every node reports its own topology.
		if z, err := zoneFromMetadata(); err == nil {
			c.Zone = z
		} else {
			l.WithError(err).Warn("unable to detect zone from metadata service")
		}
	}
	if c.Zone != "" {
		l = l.WithField(logger.ZoneKey, c.Zone)
	}

	csiNode, err := node.NewNode(c.NodeHost, c.Zone, int64(config.MaxVolumesPerNode), c.Filesystem, l)
	if err != nil {
		return nil, err
	}
	identity := identity.NewIdentity(c.DriverName, l)
	pluginServer, err := server.NewNodePluginServer(c.PluginServerAddress, csiNode, identity, l)
	if err != nil {
		return nil, err
	}
	return pluginServer, nil
}

func newControllerPluginServer(c config.Config, l *logrus.Entry) (*server.PluginServer, error) {
	svc, err := service.NewUpCloudServiceFromCredentials(c.Username, c.Password, c.Token)
	if err != nil {
		return nil, err
	}

	autoConfigureZone(svc, &c)
	l = l.WithField(logger.ZoneKey, c.Zone)
	csiController, err := controller.NewController(svc, c.Zone, config.MaxVolumesPerNode, c.DeleteResizeBackup, l, c.Labels...)
	if err != nil {
		return nil, err
	}
	identity := identity.NewIdentity(c.DriverName, l)
	pluginServer, err := server.NewControllerPluginServer(c.PluginServerAddress, csiController, identity, l)
	if err != nil {
		return nil, err
	}
	return pluginServer, nil
}

func newMonolithPluginServer(c config.Config, l *logrus.Entry) (*server.PluginServer, error) {
	svc, err := service.NewUpCloudServiceFromCredentials(c.Username, c.Password, c.Token)
	if err != nil {
		return nil, err
	}
	autoConfigureZone(svc, &c)
	l = l.WithField(logger.NodeIDKey, c.NodeHost).WithField(logger.ZoneKey, c.Zone)
	csiController, err := controller.NewController(svc, c.Zone, config.MaxVolumesPerNode, c.DeleteResizeBackup, l, c.Labels...)
	if err != nil {
		return nil, err
	}
	csiNode, err := node.NewNode(c.NodeHost, c.Zone, int64(config.MaxVolumesPerNode), c.Filesystem, l)
	if err != nil {
		return nil, err
	}
	identity := identity.NewIdentity(c.DriverName, l)
	pluginServer, err := server.NewPluginServer(c.PluginServerAddress, csiController, csiNode, identity, l)
	if err != nil {
		return nil, err
	}
	return pluginServer, nil
}

func autoConfigureZone(svc *service.UpCloudService, c *config.Config) {
	if c.Zone == "" {
		// if zone is not provided, try to use nodeHost to auto-configure zone
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if srv, err := svc.GetServerByHostname(ctx, c.NodeHost); err == nil {
			c.Zone = srv.Zone
		}
	}
}

// zoneFromMetadata reads the server's zone from the UpCloud metadata service
// (requires Metadata service to be enabled on the server).
func zoneFromMetadata() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://169.254.169.254/metadata/v1/region", nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("metadata service returned %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 256))
	if err != nil {
		return "", err
	}
	z := strings.TrimSpace(string(b))
	if z == "" {
		return "", errors.New("metadata service returned empty region")
	}
	return z, nil
}

func hostname() string {
	if n, err := os.Hostname(); err == nil {
		return n
	}
	return ""
}

func validateControllerConfig(c config.Config) error {
	if c.Zone == "" && c.NodeHost == "" {
		return errors.New("controller required that zone or valid node host is set")
	}
	return nil
}
