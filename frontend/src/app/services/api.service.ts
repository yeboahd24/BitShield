import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders, HttpParams } from '@angular/common/http';
import { Observable, throwError } from 'rxjs';
import { catchError, timeout } from 'rxjs/operators';
import { environment } from '../../environments/environment';

export interface EvaluateRequest {
  trace_id?: string;
  event: { [key: string]: any };
}

export interface EvaluateResponse {
  risk_score: number;
  risk_level: string;
  triggered: TriggeredRule[];
  evaluated_rules: number;
  execution_time_ms: number;
}

export interface TriggeredRule {
  id: number;
  name: string;
  risk_score: number;
  description?: string;
}

export interface Rule {
  id: number;
  name: string;
  description: string;
  conditions: string;
  risk_score: number;
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateRuleRequest {
  name: string;
  description: string;
  conditions: string;
  risk_score: number;
  enabled: boolean;
}

export interface UpdateRuleRequest {
  name?: string;
  description?: string;
  conditions?: string;
  risk_score?: number;
  enabled?: boolean;
}

export interface RulesListResponse {
  rules: Rule[];
  total: number;
}

export interface HealthResponse {
  status: string;
  database?: string;
  redis?: string;
}

export interface CompileBitsRequest {
  bit_names: string[];
}

export interface CompileBitsResponse {
  mask: number;
  bit_names: string[];
}

export interface Signal {
  name: string;
  bit: number;
  description: string;
}

@Injectable({
  providedIn: 'root'
})
export class ApiService {
  private readonly baseUrl = environment.apiUrl;
  private readonly headers = new HttpHeaders({
    'Content-Type': 'application/json'
  });

  constructor(private http: HttpClient) {}

  // Fraud evaluation
  evaluate(request: EvaluateRequest): Observable<EvaluateResponse> {
    return this.http.post<EvaluateResponse>(
      `${this.baseUrl}/evaluate`,
      request,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  // Rules management
  createRule(request: CreateRuleRequest): Observable<Rule> {
    return this.http.post<Rule>(
      `${this.baseUrl}/rules`,
      request,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  listRules(enabled?: boolean, limit: number = 100, offset: number = 0): Observable<RulesListResponse> {
    let params = new HttpParams()
      .set('limit', limit.toString())
      .set('offset', offset.toString());
    
    if (enabled !== undefined) {
      params = params.set('enabled', enabled.toString());
    }

    return this.http.get<RulesListResponse>(
      `${this.baseUrl}/rules`,
      { headers: this.headers, params }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  getRule(id: number): Observable<Rule> {
    return this.http.get<Rule>(
      `${this.baseUrl}/rules/${id}`,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  updateRule(id: number, request: UpdateRuleRequest): Observable<Rule> {
    return this.http.put<Rule>(
      `${this.baseUrl}/rules/${id}`,
      request,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  // Helper endpoints
  compileBits(request: CompileBitsRequest): Observable<CompileBitsResponse> {
    return this.http.post<CompileBitsResponse>(
      `${this.baseUrl}/compile-bits`,
      request,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  // Cache management
  invalidateCache(): Observable<any> {
    return this.http.post(
      `${this.baseUrl}/cache/invalidate`,
      {},
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  // Blacklist management
  addToBlacklist(userId: string, reason: string): Observable<any> {
    return this.http.post(
      `${this.baseUrl}/blacklist/add`,
      { user_id: userId, reason },
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  removeFromBlacklist(userId: string): Observable<any> {
    return this.http.post(
      `${this.baseUrl}/blacklist/remove`,
      { user_id: userId },
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  // Circuit breaker status
  getCircuitBreakerStatus(): Observable<any> {
    return this.http.get(
      `${this.baseUrl}/circuit-breakers`,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  // Signals
  listSignals(): Observable<Signal[]> {
    return this.http.get<Signal[]>(
      `${this.baseUrl}/signals`,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  // Health check
  getHealth(): Observable<HealthResponse> {
    return this.http.get<HealthResponse>(
      `${this.baseUrl}/health`,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  private handleError(error: any): Observable<never> {
    console.error('API Error:', error);
    
    let errorMessage = 'An error occurred';
    
    if (error.error && typeof error.error === 'object' && error.error.error) {
      errorMessage = error.error.error;
    } else if (error.error && typeof error.error === 'string') {
      errorMessage = error.error;
    } else if (error.message) {
      errorMessage = error.message;
    }
    
    return throwError(() => new Error(errorMessage));
  }
}