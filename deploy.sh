#!/bin/bash

# DRC Monitoring Dashboard Deployment Script
# Usage: ./deploy.sh [dev|prod|clean]

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

check_dependencies() {
    log_info "Checking dependencies..."
    
    if ! command -v docker &> /dev/null; then
        log_error "Docker is not installed. Please install Docker first."
        exit 1
    fi
    
    if ! command -v docker-compose &> /dev/null; then
        log_error "Docker Compose is not installed. Please install Docker Compose first."
        exit 1
    fi
    
    log_success "Dependencies check passed"
}

setup_environment() {
    log_info "Setting up environment..."
    
    if [ ! -f .env ]; then
        log_warning ".env file not found. Creating from .env.example..."
        cp .env.example .env
        log_warning "Please edit .env file with your database credentials before continuing."
        log_warning "Required variables: PRIMARY_DSN, DRC_DSN, ADMIN_TOKEN"
        
        read -p "Do you want to edit .env now? (y/n): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            ${EDITOR:-nano} .env
        fi
    else
        log_success ".env file exists"
    fi
}

deploy_development() {
    log_info "Deploying in development mode..."
    
    # Build and start services
    docker-compose up -d --build
    
    # Wait for services to be healthy
    log_info "Waiting for services to be healthy..."
    sleep 10
    
    # Check if services are running
    if docker-compose ps | grep -q "Up"; then
        log_success "Development deployment completed successfully!"
        echo
        echo "🌐 Frontend: http://localhost:3000"
        echo "🔧 Backend API: http://localhost:8080"
        echo "📊 Health Check: http://localhost:8080/api/health"
        echo
        echo "To view logs: docker-compose logs -f"
        echo "To stop: docker-compose down"
    else
        log_error "Some services failed to start. Check logs with: docker-compose logs"
        exit 1
    fi
}

deploy_production() {
    log_info "Deploying in production mode..."
    
    # Build and start services
    docker-compose -f docker-compose.prod.yml up -d --build
    
    # Wait for services to be healthy
    log_info "Waiting for services to be healthy..."
    sleep 15
    
    # Check if services are running
    if docker-compose -f docker-compose.prod.yml ps | grep -q "Up"; then
        log_success "Production deployment completed successfully!"
        echo
        echo "🌐 Application: http://localhost"
        echo "🔧 Backend API: http://localhost:8080"
        echo "📊 Health Check: http://localhost:8080/api/health"
        echo
        echo "To view logs: docker-compose -f docker-compose.prod.yml logs -f"
        echo "To stop: docker-compose -f docker-compose.prod.yml down"
    else
        log_error "Some services failed to start. Check logs with: docker-compose -f docker-compose.prod.yml logs"
        exit 1
    fi
}

deploy_with_proxy() {
    log_info "Deploying with Traefik reverse proxy..."
    
    # Start services with proxy profile
    docker-compose --profile proxy up -d --build
    
    # Wait for services to be healthy
    log_info "Waiting for services to be healthy..."
    sleep 15
    
    log_success "Deployment with proxy completed!"
    echo
    echo "🌐 Frontend: http://drc.localhost"
    echo "🔧 Backend API: http://drc-api.localhost"
    echo "🔄 Traefik Dashboard: http://localhost:8090"
    echo
    echo "Note: You may need to add entries to your /etc/hosts file:"
    echo "127.0.0.1 drc.localhost"
    echo "127.0.0.1 drc-api.localhost"
}

clean_deployment() {
    log_info "Cleaning up deployment..."
    
    # Stop and remove all containers
    docker-compose down -v --remove-orphans 2>/dev/null || true
    docker-compose -f docker-compose.prod.yml down -v --remove-orphans 2>/dev/null || true
    
    # Clean up Docker system
    docker system prune -f
    docker volume prune -f
    
    log_success "Cleanup completed!"
}

show_status() {
    log_info "Current deployment status:"
    echo
    echo "Development Environment:"
    docker-compose ps 2>/dev/null || echo "Not running"
    echo
    echo "Production Environment:"
    docker-compose -f docker-compose.prod.yml ps 2>/dev/null || echo "Not running"
}

show_help() {
    echo "DRC Monitoring Dashboard Deployment Script"
    echo "==========================================="
    echo
    echo "Usage: $0 [COMMAND]"
    echo
    echo "Commands:"
    echo "  dev     Deploy in development mode"
    echo "  prod    Deploy in production mode"
    echo "  proxy   Deploy with Traefik reverse proxy"
    echo "  clean   Clean up all deployments"
    echo "  status  Show current deployment status"
    echo "  logs    Show logs for running services"
    echo "  help    Show this help message"
    echo
    echo "Examples:"
    echo "  $0 dev                 # Start development environment"
    echo "  $0 prod                # Start production environment"
    echo "  $0 clean               # Clean up everything"
}

# Main script
case ${1:-help} in
    dev)
        check_dependencies
        setup_environment
        deploy_development
        ;;
    prod)
        check_dependencies
        setup_environment
        deploy_production
        ;;
    proxy)
        check_dependencies
        setup_environment
        deploy_with_proxy
        ;;
    clean)
        clean_deployment
        ;;
    status)
        show_status
        ;;
    logs)
        if docker-compose ps -q | grep -q .; then
            docker-compose logs -f
        elif docker-compose -f docker-compose.prod.yml ps -q | grep -q .; then
            docker-compose -f docker-compose.prod.yml logs -f
        else
            log_warning "No running services found"
        fi
        ;;
    help|--help|-h)
        show_help
        ;;
    *)
        log_error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac
