# DRC Monitoring Dashboard - Docker Deployment

This document provides instructions for deploying the DRC Monitoring Dashboard using Docker and Docker Compose.

## Prerequisites

- Docker (version 20.10 or higher)
- Docker Compose (version 2.0 or higher)
- PostgreSQL databases (Primary and DRC) accessible from Docker containers

## Quick Start

### 1. Environment Setup

Copy the environment example file and configure it:

```bash
cp .env.example .env
# Edit .env with your database credentials and settings
```

Required environment variables:
```bash
PRIMARY_DSN=postgres://user:password@host:port/database?sslmode=disable
DRC_DSN=postgres://user:password@host:port/database?sslmode=disable
ADMIN_TOKEN=your-secure-admin-token-here
```

### 2. Deploy with Script (Recommended)

Make the deployment script executable:
```bash
chmod +x deploy.sh
```

Deploy in development mode:
```bash
./deploy.sh dev
```

Deploy in production mode:
```bash
./deploy.sh prod
```

### 3. Deploy with Make (Alternative)

Using Makefile commands:
```bash
# Development
make setup    # Setup .env file
make dev      # Start development environment

# Production
make prod     # Start production environment

# With reverse proxy
make proxy    # Start with Traefik proxy
```

### 4. Manual Docker Compose

Development deployment:
```bash
docker-compose up -d --build
```

Production deployment:
```bash
docker-compose -f docker-compose.prod.yml up -d --build
```

## Access Points

### Development Mode
- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **Health Check**: http://localhost:8080/api/health

### Production Mode
- **Application**: http://localhost (port 80)
- **Backend API**: http://localhost:8080
- **Health Check**: http://localhost:8080/api/health

### With Traefik Proxy
- **Frontend**: http://drc.localhost
- **Backend API**: http://drc-api.localhost
- **Traefik Dashboard**: http://localhost:8090

Note: For local development with custom domains, add to `/etc/hosts`:
```
127.0.0.1 drc.localhost
127.0.0.1 drc-api.localhost
```

## Configuration

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PRIMARY_DSN` | Primary PostgreSQL connection string | - | Yes |
| `DRC_DSN` | DRC PostgreSQL connection string | - | Yes |
| `ADMIN_TOKEN` | Admin token for resync operations | - | Yes |
| `RESYNC_CMD` | Command for database resync | `sudo /usr/local/bin/drc-resync.sh` | No |
| `PORT` | Backend port | `8080` | No |
| `FRONTEND_PORT` | Frontend port | `3000` (dev), `80` (prod) | No |
| `REACT_APP_API_BASE` | Frontend API endpoint | `http://localhost:8080` | No |

### Docker Compose Profiles

- **Default**: Basic frontend + backend
- **proxy**: Includes Traefik reverse proxy
- **production**: Production optimized configuration

## Management

### View Logs
```bash
# Development
docker-compose logs -f

# Production
docker-compose -f docker-compose.prod.yml logs -f

# Using scripts
./deploy.sh logs
```

### Monitor Resources
```bash
# Using Make
make monitor

# Using Docker
docker stats $(docker-compose ps -q)
```

### Health Checks
```bash
# Using Make
make health

# Manual check
curl http://localhost:8080/api/health
```

### Stop Services
```bash
# Development
docker-compose down

# Production
docker-compose -f docker-compose.prod.yml down

# Using scripts
./deploy.sh clean
```

## Troubleshooting

### Common Issues

1. **Port conflicts**: Ensure ports 3000, 8080, and 80 are not in use
2. **Database connectivity**: Verify PostgreSQL servers are accessible
3. **Permission issues**: Ensure Docker has necessary permissions

### Debug Commands

```bash
# Check container status
docker-compose ps

# View container logs
docker-compose logs [service-name]

# Execute commands in container
docker-compose exec drc-backend sh
docker-compose exec drc-frontend sh

# Rebuild containers
docker-compose up -d --build --force-recreate
```

### Database Connection Testing

```bash
# Test from backend container
docker-compose exec drc-backend ./main --test-db
```

## Security Considerations

### Production Deployment

1. **Change default ports**: Configure custom ports in production
2. **Use strong admin token**: Generate a secure random token
3. **Enable SSL**: Configure SSL certificates for HTTPS
4. **Network security**: Use Docker networks and firewall rules
5. **Database security**: Use strong database credentials and SSL

### SSL Configuration (Production)

For production with SSL, create nginx configuration:

```bash
mkdir -p nginx/ssl
# Place your SSL certificates in nginx/ssl/
# Update nginx configuration for HTTPS
```

## Backup and Recovery

### Backup Configuration
```bash
# Backup environment
make backup-env

# Backup volumes
docker run --rm -v drc-logs:/data -v $(pwd):/backup alpine tar czf /backup/drc-logs-backup.tar.gz /data
```

### Recovery
```bash
# Restore from backup
docker run --rm -v drc-logs:/data -v $(pwd):/backup alpine tar xzf /backup/drc-logs-backup.tar.gz -C /
```

## Scaling and Performance

### Resource Limits

Production configuration includes resource limits:
- Backend: 512MB RAM, 0.5 CPU
- Frontend: 256MB RAM, 0.3 CPU

### Horizontal Scaling

For high availability, consider:
- Load balancer (nginx/HAProxy)
- Multiple backend instances
- Database clustering
- Container orchestration (Kubernetes)

## Support

For issues and questions:
1. Check logs: `./deploy.sh logs`
2. Verify configuration: `./deploy.sh status`
3. Clean and redeploy: `./deploy.sh clean && ./deploy.sh dev`
