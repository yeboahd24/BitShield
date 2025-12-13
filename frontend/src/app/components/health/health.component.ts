import { Component, OnInit, OnDestroy } from '@angular/core';
import { ApiService, HealthResponse } from '../../services/api.service';
import { interval, Subscription } from 'rxjs';

@Component({
  selector: 'app-health',
  templateUrl: './health.component.html',
  styleUrls: ['./health.component.css']
})
export class HealthComponent implements OnInit, OnDestroy {
  health: HealthResponse | null = null;
  circuitBreakerStatus: any = null;
  loading = false;
  error: string | null = null;
  autoRefresh = true;
  refreshInterval = 5000; // 5 seconds
  Object = Object; // Make Object available in template
  
  private refreshSubscription: Subscription | null = null;

  constructor(private apiService: ApiService) {}

  ngOnInit() {
    this.loadHealthData();
    this.startAutoRefresh();
  }

  ngOnDestroy() {
    this.stopAutoRefresh();
  }

  loadHealthData() {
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

  startAutoRefresh() {
    if (this.autoRefresh) {
      this.refreshSubscription = interval(this.refreshInterval).subscribe(() => {
        this.loadHealthData();
      });
    }
  }

  stopAutoRefresh() {
    if (this.refreshSubscription) {
      this.refreshSubscription.unsubscribe();
      this.refreshSubscription = null;
    }
  }

  toggleAutoRefresh() {
    this.autoRefresh = !this.autoRefresh;
    if (this.autoRefresh) {
      this.startAutoRefresh();
    } else {
      this.stopAutoRefresh();
    }
  }

  manualRefresh() {
    this.loadHealthData();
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

  getCircuitBreakerClass(state: string): string {
    switch (state?.toLowerCase()) {
      case 'closed': return 'cb-closed';
      case 'open': return 'cb-open';
      case 'half-open': return 'cb-half-open';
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

  getLastUpdated(): string {
    return new Date().toLocaleTimeString();
  }

  getCircuitBreakerState(value: any): string {
    if (value && typeof value === 'object' && value.state) {
      return value.state;
    }
    return 'unknown';
  }

  getCircuitBreakerIcon(value: any): string {
    const state = this.getCircuitBreakerState(value);
    switch (state) {
      case 'closed': return 'check_circle';
      case 'open': return 'cancel';
      default: return 'warning';
    }
  }

  hasCircuitBreakerDetails(value: any): boolean {
    return value && typeof value === 'object' && (value.failures || value.successes);
  }

  getCircuitBreakerDetails(value: any): string {
    if (!this.hasCircuitBreakerDetails(value)) return '';
    const failures = value.failures || 0;
    const successes = value.successes || 0;
    return `Failures: ${failures} | Successes: ${successes}`;
  }
}