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
  event_mask: number;
  triggered: TriggeredRule[];
  risk_score: number;
  risk_level: string;
}

export interface TriggeredRule {
  id: number;
  name: string;
  severity?: string;
  risk_score?: number;
  description?: string;
}

export interface Rule {
  id: number;
  name: string;
  mask: number;
  severity: string;
  score: number;
  description?: string;
  enabled: boolean;
  created_at: string;
  updated_at?: string;
}

export interface CreateRuleRequest {
  name: string;
  mask: number;
  severity: string;
  score: number;
  description?: string;
  enabled: boolean;
}

export interface UpdateRuleRequest {
  name?: string;
  mask?: number;
  severity?: string;
  score?: number;
  description?: string;
  enabled?: boolean;
}

export interface RulesListResponse {
  rules?: Rule[];
  total?: number;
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
  id: number;
  name: string;
  bit_position: number;
  description: string;
  enabled: boolean;
  created_at: string;
}

export interface RuleTemplate {
  id: number;
  name: string;
  description: string;
  category: string;
  mask: number;
  severity: 'low' | 'medium' | 'high' | 'critical';
  score: number;
  conditions: TemplateCondition[];
  use_count: number;
  effectiveness_rating: number;
}

export interface TemplateCondition {
  signal_name: string;
  signal_id: number;
  bit_position: number;
  description: string;
}

export interface RiskAssessment {
  risk_level: 'low' | 'medium' | 'high' | 'critical';
  confidence: number;
  suggested_score: number;
  warnings: string[];
  recommendations: string[];
  estimated_false_positives: number;
  estimated_coverage: number;
}

export interface BitmaskValidation {
  is_valid: boolean;
  active_signals: string[];
  conflicting_signals: string[];
  performance_impact: 'low' | 'medium' | 'high';
  recommendations: string[];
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

  listRules(enabled?: boolean, limit: number = 100, offset: number = 0): Observable<Rule[]> {
    let params = new HttpParams()
      .set('limit', limit.toString())
      .set('offset', offset.toString());
    
    if (enabled !== undefined) {
      params = params.set('enabled', enabled.toString());
    }

    return this.http.get<Rule[]>(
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
  getSignals(): Observable<Signal[]> {
    return this.http.get<Signal[]>(
      `${this.baseUrl}/signals`,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  listSignals(): Observable<Signal[]> {
    return this.getSignals();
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

  // Rule Templates
  getRuleTemplates(): Observable<RuleTemplate[]> {
    return this.http.get<RuleTemplate[]>(
      `${this.baseUrl}/rule-templates`,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  // Risk Assessment
  assessRuleRisk(rule: any): Observable<RiskAssessment> {
    return this.http.post<RiskAssessment>(
      `${this.baseUrl}/rules/assess-risk`, 
      rule,
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }

  // Bitmask utilities
  validateBitmask(mask: number): Observable<BitmaskValidation> {
    return this.http.post<BitmaskValidation>(
      `${this.baseUrl}/bitmask/validate`, 
      { mask },
      { headers: this.headers }
    ).pipe(
      timeout(environment.apiTimeout),
      catchError(this.handleError)
    );
  }
}