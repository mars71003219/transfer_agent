package transfer

import (
	"fmt"
	"sync"
	"time"

	"satlogagent/internal/config"
	"satlogagent/internal/logger"
)

type PooledConnection struct {
	Client     TransferClient
	LastUsed   time.Time
	InUse      bool
	ServerName string
}

type ConnectionPool struct {
	connections map[string][]*PooledConnection
	maxPerServer int
	mu          sync.Mutex
}

func NewConnectionPool(maxPerServer int) *ConnectionPool {
	return &ConnectionPool{
		connections:  make(map[string][]*PooledConnection),
		maxPerServer: maxPerServer,
	}
}

func (cp *ConnectionPool) Get(serverName string, serverCfg *config.ServerConfig) (TransferClient, error) {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	conns, exists := cp.connections[serverName]
	if exists {
		for _, conn := range conns {
			if !conn.InUse {
				conn.InUse = true
				conn.LastUsed = time.Now()
				logger.Debug("Reusing pooled connection for server %s", serverName)
				return conn.Client, nil
			}
		}
	}

	if !exists || len(conns) < cp.maxPerServer {
		var client TransferClient
		if serverCfg.Protocol == config.ProtocolFTPS {
			client = NewFTPSClient(serverCfg)
		} else if serverCfg.Protocol == config.ProtocolSFTP {
			client = NewSFTPClient(serverCfg)
		} else {
			return nil, fmt.Errorf("unsupported protocol: %s", serverCfg.Protocol)
		}

		if err := client.Connect(); err != nil {
			return nil, fmt.Errorf("failed to create new connection: %w", err)
		}

		pooledConn := &PooledConnection{
			Client:     client,
			LastUsed:   time.Now(),
			InUse:      true,
			ServerName: serverName,
		}

		cp.connections[serverName] = append(cp.connections[serverName], pooledConn)
		logger.Info("Created new pooled connection for server %s (total: %d)", serverName, len(cp.connections[serverName]))

		return client, nil
	}

	return nil, fmt.Errorf("connection pool exhausted for server %s", serverName)
}

func (cp *ConnectionPool) Release(serverName string, client TransferClient) {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	conns, exists := cp.connections[serverName]
	if !exists {
		return
	}

	for _, conn := range conns {
		if conn.Client == client {
			conn.InUse = false
			conn.LastUsed = time.Now()
			logger.Debug("Released connection for server %s", serverName)
			return
		}
	}
}

func (cp *ConnectionPool) CleanIdle(maxIdleTime time.Duration) {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	now := time.Now()

	for serverName, conns := range cp.connections {
		newConns := make([]*PooledConnection, 0)

		for _, conn := range conns {
			if !conn.InUse && now.Sub(conn.LastUsed) > maxIdleTime {
				conn.Client.Disconnect()
				logger.Info("Closed idle connection for server %s", serverName)
			} else {
				newConns = append(newConns, conn)
			}
		}

		if len(newConns) > 0 {
			cp.connections[serverName] = newConns
		} else {
			delete(cp.connections, serverName)
		}
	}
}

func (cp *ConnectionPool) CloseAll() {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	for serverName, conns := range cp.connections {
		for _, conn := range conns {
			conn.Client.Disconnect()
		}
		logger.Info("Closed all connections for server %s", serverName)
	}

	cp.connections = make(map[string][]*PooledConnection)
}

func (cp *ConnectionPool) GetStats() map[string]interface{} {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	stats := make(map[string]interface{})
	totalConns := 0
	inUseConns := 0

	for serverName, conns := range cp.connections {
		serverInUse := 0
		for _, conn := range conns {
			if conn.InUse {
				serverInUse++
				inUseConns++
			}
		}
		totalConns += len(conns)

		stats[serverName] = map[string]int{
			"total": len(conns),
			"in_use": serverInUse,
		}
	}

	stats["total_connections"] = totalConns
	stats["in_use_connections"] = inUseConns

	return stats
}

func (cp *ConnectionPool) StartMaintenance(interval time.Duration, maxIdleTime time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			cp.CleanIdle(maxIdleTime)
		}
	}()
}
