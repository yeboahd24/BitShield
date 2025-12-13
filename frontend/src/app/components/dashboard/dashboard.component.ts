import { Component, OnInit } from '@angular/core';
import { ApiService, HealthResponse } from '../../services/api.service';

@Component({
  selector: 'app-dashboard',
  templateUrl: './dashboard.component.html',
  styleUrls: ['./dashboard.component.css']
})
export class DashboardComponent implements OnInit {
  health: HealthResponse | null = null;
  circuitBreakerStatus: any = null;
  loading = true;
  error: string | null = null;
  Object = Object; // Make Object available in template

  constructor(private apiService: ApiService) {}

  ngOnInit() {
    this.loadDashboardData();
  }

  loadDashboardData() {
    this.loading = true;
    this.error = null;

    // Load health status
    this.apiService.getHealth().subscribe({
      next: (health) => {
        this.health = health;
        this.loading = false;
      },
      error: (error) => {
        this.error = error.message;
        this.loading = false;
      }
    });

    // Load circuit breaker status
    this.apiService.getCircuitBreakerStatus().subscribe({
      next: (status) => {
        this.circuitBreakerStatus = status;
      },
      error: (error) => {
        console.error('Failed to load circuit breaker status:', error);
      }
    });
  }

  refresh() {
    this.loadDashboardData();
  }

  getHealthStatusClass(): string {
    if (!this.health) return '';
    
    switch (this.health.status) {
      case 'healthy': return 'status-healthy';
      case 'degraded': return 'status-degraded';
      case 'unhealthy': return 'status-unhealthy';
      default: return '';
    }
  }

  getServiceStatusClass(status: string): string {
    switch (status) {
      case 'up': return 'status-up';
      case 'down': return 'status-down';
      default: return '';
    }
  }

  invalidateCache() {
    this.apiService.invalidateCache().subscribe({
      next: () => {
        console.log('Cache invalidated successfully');
      },
      error: (error) => {
        console.error('Failed to invalidate cache:', error);
      }
    });
  }

  getApiUrl(): string {
    return this.apiService['baseUrl'] || 'Unknown';
  }

  getCurrentTime(): string {
    return new Date().toLocaleString();
  }

  getCircuitBreakerStatusClass(value: any): string {
    const state = this.getCircuitBreakerState(value);
    return `cb-${state.toLowerCase()}`;
  }

  getCircuitBreakerState(value: any): string {
    if (value && typeof value === 'object' && value.state) {
      return value.state;
    }
    return 'unknown';
  }
}