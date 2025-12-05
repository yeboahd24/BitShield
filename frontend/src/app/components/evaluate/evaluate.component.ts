import { Component, OnInit } from '@angular/core';
import { FormBuilder, FormGroup, Validators } from '@angular/forms';
import { ApiService, EvaluateRequest, EvaluateResponse, Signal } from '../../services/api.service';

@Component({
  selector: 'app-evaluate',
  templateUrl: './evaluate.component.html',
  styleUrls: ['./evaluate.component.css']
})
export class EvaluateComponent implements OnInit {
  evaluateForm: FormGroup;
  result: EvaluateResponse | null = null;
  loading = false;
  error: string | null = null;
  signals: Signal[] = [];
  
  // Sample events for quick testing
  sampleEvents = [
    {
      name: 'High Amount Transaction',
      event: {
        amount: 5000,
        currency: 'USD',
        country: 'RU',
        user_id: 'user123',
        transaction_type: 'payment',
        merchant: 'suspicious_merchant'
      }
    },
    {
      name: 'Normal Transaction',
      event: {
        amount: 50,
        currency: 'USD',
        country: 'US',
        user_id: 'user456',
        transaction_type: 'payment',
        merchant: 'amazon'
      }
    },
    {
      name: 'Blacklisted User',
      event: {
        amount: 100,
        currency: 'USD',
        country: 'US',
        user_id: 'blacklisted_user',
        transaction_type: 'payment'
      }
    }
  ];

  constructor(
    private fb: FormBuilder,
    private apiService: ApiService
  ) {
    this.evaluateForm = this.fb.group({
      traceId: [''],
      eventJson: ['', Validators.required]
    });
  }

  ngOnInit() {
    this.loadSignals();
    this.loadSampleEvent();
  }

  loadSignals() {
    this.apiService.listSignals().subscribe({
      next: (signals) => {
        this.signals = signals;
      },
      error: (error) => {
        console.error('Failed to load signals:', error);
      }
    });
  }

  loadSampleEvent(index: number = 0) {
    if (this.sampleEvents[index]) {
      this.evaluateForm.patchValue({
        eventJson: JSON.stringify(this.sampleEvents[index].event, null, 2)
      });
    }
  }

  onSubmit() {
    if (this.evaluateForm.valid) {
      this.loading = true;
      this.error = null;
      this.result = null;

      try {
        const eventData = JSON.parse(this.evaluateForm.get('eventJson')?.value);
        const request: EvaluateRequest = {
          event: eventData
        };

        const traceId = this.evaluateForm.get('traceId')?.value;
        if (traceId) {
          request.trace_id = traceId;
        }

        this.apiService.evaluate(request).subscribe({
          next: (response) => {
            this.result = response;
            this.loading = false;
          },
          error: (error) => {
            this.error = error.message;
            this.loading = false;
          }
        });
      } catch (e) {
        this.error = 'Invalid JSON format';
        this.loading = false;
      }
    }
  }

  getRiskLevelClass(): string {
    if (!this.result) return '';
    
    switch (this.result.risk_level.toLowerCase()) {
      case 'low': return 'risk-low';
      case 'medium': return 'risk-medium';
      case 'high': return 'risk-high';
      default: return '';
    }
  }

  formatJson(obj: any): string {
    return JSON.stringify(obj, null, 2);
  }

  clearForm() {
    this.evaluateForm.reset();
    this.result = null;
    this.error = null;
  }

  generateTraceId() {
    const traceId = 'trace_' + Math.random().toString(36).substr(2, 9);
    this.evaluateForm.patchValue({ traceId });
  }
}