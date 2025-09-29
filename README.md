# DRC Monitoring Dashboard

A comprehensive monitoring dashboard for PostgreSQL Primary and DRC (Disaster Recovery Center) replication status. This project includes a **React** frontend and a **Go** backend that monitors PostgreSQL replication, shows streaming/lag metrics, and provides a secure endpoint to trigger DRC resync operations.

![Dashboard Preview](https://img.shields.io/badge/Status-Production%20Ready-green)
![Go](https://img.shields.io/badge/Go-1.21+-blue)
![React](https://img.shields.io/badge/React-18+-blue)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-Compatible-blue)

## Features

### **Real-time Monitoring**
- PostgreSQL Primary and DRC connection status
- Replication streaming status and lag metrics
- WAL (Write-Ahead Log) position tracking
- Automatic 5-second refresh intervals

### **Dashboard Interface**
- Clean, responsive web interface
- Status indicators with color-coded alerts
- Detailed replication metrics table
- Raw data view for debugging

### **DRC Resync Capability**
- Secure manual resync trigger
- Token-based authentication
- Safe `pg_basebackup` operations
- Real-time resync status feedback

### **Security Features**
- Bearer token authentication for resync operations
- Masked sensitive information in logs
- CORS protection
- Input validation and error handling

## Project Structure

```
drc-monitoring-dashboard/
├── backend/                    # Go backend API
│   ├── main.go                # Main Go server
│   ├── go.mod                 # Go dependencies
│   ├── resync.sh              # DRC resync script
│   ├── drc-resync.service     # systemd service file
│   └── Dockerfile             # Backend container
├── frontend/                   # React frontend
│   ├── src/
│   │   ├── App.js             # Main application component
│   │   ├── components/        # React components
│   │   │   ├── StatusCard.js  # Database status display
│   │   │   └── ReplicationTable.js # Replication metrics table
│   │   ├── index.css          # Application styles
│   │   └── index.js           # React entry point
│   ├── public/
│   │   └── index.html         # HTML template
│   ├── package.json           # Node.js dependencies
│   ├── Dockerfile             # Frontend container
│   └── nginx.conf             # Nginx configuration
├── docker-compose.yml         # Docker Compose setup
├── .env.example               # Environment variables template
└── README.md                  # This file
```

## Quick Start

### Prerequisites

- **Go 1.21+** (for backend development)
- **Node.js 18+** (for frontend development)
- **PostgreSQL** Primary and DRC instances
- **Docker & Docker Compose** (for containerized deployment)

### 1. Clone and Setup

```bash
git clone <repository-url>
cd drc-monitoring-dashboard

# Copy environment template
cp .env.example .env
```

### 2. Configure Environment Variables

Edit `.env` file with your PostgreSQL connection details:

```bash
# Backend Configuration
PRIMARY_DSN=postgres://username:password@primary-host:5432/database?sslmode=disable
DRC_DSN=postgres://username:password@drc-host:5432/database?sslmode=disable
ADMIN_TOKEN=your-very-long-random-secure-token-here
RESYNC_CMD=sudo /usr/local/bin/drc-resync.sh
PORT=8080

# Frontend Configuration
REACT_APP_API_BASE=http://localhost:8080
```

### 3. Development Setup

#### Backend (Go)
```bash
cd backend
go mod download
go run main.go
```

#### Frontend (React)
```bash
cd frontend
npm install
npm start
```

### 4. Production Deployment

#### Using Docker Compose
```bash
docker-compose up -d
```

#### Manual Deployment
```bash
# Build backend
cd backend
go build -o drc-monitor main.go

# Build frontend
cd frontend
npm run build

# Deploy using your preferred method
```

## Configuration

### Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `PRIMARY_DSN` | PostgreSQL primary connection string | `postgres://username:password@primary-host:5432/database` |
| `DRC_DSN` | PostgreSQL DRC connection string | `postgres://username:password@drc-host:5432/database` |
| `ADMIN_TOKEN` | Bearer token for resync endpoint | `your-secure-random-token` |
| `RESYNC_CMD` | Command to execute for resync | `sudo /usr/local/bin/drc-resync.sh` |
| `PORT` | Backend server port | `8080` |

### Resync Script Setup

1. **Install the resync script:**
```bash
sudo cp backend/resync.sh /usr/local/bin/drc-resync.sh
sudo chown root:root /usr/local/bin/drc-resync.sh
sudo chmod 750 /usr/local/bin/drc-resync.sh
```

2. **Configure sudoers** (if running backend as non-root):
```bash
# Create /etc/sudoers.d/drc-resync
echo "appuser ALL=(root) NOPASSWD: /usr/local/bin/drc-resync.sh" | sudo tee /etc/sudoers.d/drc-resync
```

3. **systemd service** (optional):
```bash
sudo cp backend/drc-resync.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable drc-resync.service
```

## API Endpoints

### `GET /health`
Health check endpoint

**Response:**
```json
{
  "status": "ok",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

### `GET /api/status`
Get comprehensive replication status

**Response:**
```json
{
  "primary_replication": [
    {
      "application_name": "drc_replica",
      "client_addr": "10.0.0.100",
      "state": "streaming",
      "sync_state": "async",
      "write_lsn": "0/1000000",
      "flush_lsn": "0/1000000",
      "replay_lsn": "0/1000000",
      "replay_lag_sec": 0
    }
  ],
  "drc_in_recovery": true,
  "drc_last_wal_receive_lsn": "0/1000000",
  "drc_last_wal_replay_lsn": "0/1000000",
  "primary_status": {
    "connected": true
  },
  "drc_status": {
    "connected": true
  },
  "timestamp": "2024-01-01T12:00:00Z",
  "replication_lag_bytes": 0
}
```

### `POST /api/resync`
Trigger DRC resync operation

**Headers:**
```
Authorization: Bearer <admin-token>
```

**Response:**
```json
{
  "status": "success",
  "output": "Resync completed successfully"
}
```

## Monitoring Metrics

### Database Status Indicators
- **Connected/Disconnected**: Database connectivity status
- **In Recovery**: DRC recovery mode status
- **Active Replications**: Number of active replication connections

### Replication Metrics
- **Application Name**: Replication connection identifier
- **Client Address**: IP address of replica
- **State**: Replication state (streaming, catchup, etc.)
- **Sync State**: Synchronization mode (async, sync)
- **LSN Positions**: WAL Log Sequence Numbers
- **Lag Time**: Replication delay in seconds
- **Lag Bytes**: Replication delay in bytes

### Color Coding
- **Green**: Healthy/Connected/Low lag
- **Yellow**: Warning/Medium lag
- **Red**: Error/Disconnected/High lag

## Security Considerations

### **Authentication**
- Use strong, random tokens for `ADMIN_TOKEN`
- Store tokens securely (environment variables, secrets management)
- Rotate tokens regularly

### **Network Security**
- Use TLS/HTTPS in production
- Restrict network access to dashboard
- Configure PostgreSQL SSL connections
- Use VPN or private networks when possible

### **Access Control**
- Limit resync script execution permissions
- Use dedicated service accounts
- Implement logging and audit trails
- Regular security reviews

### **Best Practices**
- Monitor dashboard access logs
- Set up alerts for failed resync operations
- Test resync procedures regularly
- Document incident response procedures

## Troubleshooting

### Common Issues

#### Connection Errors
```
Error: connection refused
```
**Solution:** Verify PostgreSQL connection strings and network connectivity

#### Permission Denied on Resync
```
Error: permission denied
```
**Solution:** Check sudoers configuration and script permissions

#### Frontend Can't Reach Backend
```
Error: HTTP 404 or CORS error
```
**Solution:** Verify `REACT_APP_API_BASE` configuration and CORS settings

### Debugging

1. **Enable verbose logging** in Go backend
2. **Check browser console** for frontend errors
3. **Verify environment variables** are loaded correctly
4. **Test PostgreSQL connections** manually
5. **Check systemd logs** for service issues

```bash
# Backend logs
journalctl -u drc-monitor -f

# Docker logs
docker-compose logs -f

# Test PostgreSQL connection
psql "postgres://username:password@hostname:5432/database?sslmode=disable"
```

## Development

### Adding New Features

1. **Backend changes**: Modify `backend/main.go`
2. **Frontend changes**: Add components in `frontend/src/components/`
3. **Styling**: Update `frontend/src/index.css`
4. **API changes**: Update documentation

### Testing

```bash
# Backend tests
cd backend
go test ./...

# Frontend tests
cd frontend
npm test
```

### Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For issues and questions:
- Create an issue in the repository
- Check existing documentation
- Review troubleshooting section

---

**Warning**: The resync operation is destructive and will replace the DRC data directory. Always ensure you have proper backups and test the resync procedure in a non-production environment first.
