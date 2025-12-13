import { Injectable } from '@angular/core';
import { ApiService, RuleTemplate } from '../../services/api.service';
import { Observable, of } from 'rxjs';

@Injectable({
  providedIn: 'root'
})
export class RuleTemplatesService {

  constructor(private apiService: ApiService) {}

  // Predefined rule templates for common fraud patterns
  private defaultTemplates: RuleTemplate[] = [
    {
      id: 1,
      name: 'High-Risk Transaction',
      description: 'Flags large transactions from suspicious sources',
      category: 'Transaction Risk',
      mask: 67, // HIGH_AMOUNT + VPN_IP + NEW_DEVICE
      severity: 'high',
      score: 80,
      conditions: [
        {
          signal_name: 'HIGH_AMOUNT',
          signal_id: 1,
          bit_position: 0,
          description: 'Transaction amount exceeds threshold'
        },
        {
          signal_name: 'VPN_IP',
          signal_id: 2,
          bit_position: 1,
          description: 'Connection through VPN detected'
        },
        {
          signal_name: 'NEW_DEVICE',
          signal_id: 3,
          bit_position: 6,
          description: 'Unrecognized device fingerprint'
        }
      ],
      use_count: 1247,
      effectiveness_rating: 8.7
    },
    {
      id: 2,
      name: 'Account Takeover Protection',
      description: 'Detects suspicious login patterns and device changes',
      category: 'Account Security',
      mask: 280, // MULTIPLE_FAILED_LOGINS + FOREIGN_IP + ODD_HOUR
      severity: 'critical',
      score: 95,
      conditions: [
        {
          signal_name: 'MULTIPLE_FAILED_LOGINS',
          signal_id: 4,
          bit_position: 3,
          description: 'Multiple failed login attempts detected'
        },
        {
          signal_name: 'FOREIGN_IP',
          signal_id: 5,
          bit_position: 4,
          description: 'Login from foreign country'
        },
        {
          signal_name: 'ODD_HOUR',
          signal_id: 6,
          bit_position: 8,
          description: 'Transaction at unusual time'
        }
      ],
      use_count: 892,
      effectiveness_rating: 9.2
    },
    {
      id: 3,
      name: 'Card Testing Prevention',
      description: 'Identifies card validation attacks and testing patterns',
      category: 'Payment Fraud',
      mask: 1560, // MULTIPLE_CARDS + SMALL_AMOUNTS + HIGH_VELOCITY
      severity: 'medium',
      score: 65,
      conditions: [
        {
          signal_name: 'MULTIPLE_CARDS',
          signal_id: 7,
          bit_position: 3,
          description: 'Multiple payment methods used'
        },
        {
          signal_name: 'SMALL_AMOUNTS',
          signal_id: 8,
          bit_position: 9,
          description: 'Pattern of small test transactions'
        },
        {
          signal_name: 'HIGH_VELOCITY',
          signal_id: 9,
          bit_position: 10,
          description: 'Rapid succession of transactions'
        }
      ],
      use_count: 645,
      effectiveness_rating: 7.8
    },
    {
      id: 4,
      name: 'Geographic Anomaly',
      description: 'Flags transactions from unexpected locations',
      category: 'Location Risk',
      mask: 2064, // FOREIGN_IP + IMPOSSIBLE_TRAVEL + VPN_IP
      severity: 'medium',
      score: 55,
      conditions: [
        {
          signal_name: 'FOREIGN_IP',
          signal_id: 5,
          bit_position: 4,
          description: 'Connection from foreign country'
        },
        {
          signal_name: 'IMPOSSIBLE_TRAVEL',
          signal_id: 10,
          bit_position: 11,
          description: 'Travel time physically impossible'
        },
        {
          signal_name: 'VPN_IP',
          signal_id: 2,
          bit_position: 1,
          description: 'VPN or proxy detected'
        }
      ],
      use_count: 423,
      effectiveness_rating: 8.1
    },
    {
      id: 5,
      name: 'Behavioral Anomaly',
      description: 'Detects unusual user behavior patterns',
      category: 'Behavioral Analysis',
      mask: 4368, // UNUSUAL_PATTERN + ODD_HOUR + HIGH_VELOCITY
      severity: 'low',
      score: 35,
      conditions: [
        {
          signal_name: 'UNUSUAL_PATTERN',
          signal_id: 11,
          bit_position: 12,
          description: 'Deviation from normal user behavior'
        },
        {
          signal_name: 'ODD_HOUR',
          signal_id: 6,
          bit_position: 8,
          description: 'Activity at unusual time'
        },
        {
          signal_name: 'HIGH_VELOCITY',
          signal_id: 9,
          bit_position: 10,
          description: 'Unusually fast transaction rate'
        }
      ],
      use_count: 789,
      effectiveness_rating: 6.9
    }
  ];

  getRuleTemplates(): Observable<RuleTemplate[]> {
    // Try to get from API, fallback to defaults
    try {
      return this.apiService.getRuleTemplates();
    } catch {
      return of(this.defaultTemplates);
    }
  }

  getTemplatesByCategory(category: string): Observable<RuleTemplate[]> {
    return new Observable(observer => {
      this.getRuleTemplates().subscribe(templates => {
        const filtered = templates.filter(t => t.category === category);
        observer.next(filtered);
        observer.complete();
      });
    });
  }

  getTemplateCategories(): string[] {
    return [
      'Transaction Risk',
      'Account Security', 
      'Payment Fraud',
      'Location Risk',
      'Behavioral Analysis',
      'Device Security',
      'Time-based Risk'
    ];
  }

  applyTemplate(template: RuleTemplate): any {
    return {
      name: template.name,
      description: template.description,
      severity: template.severity,
      score: template.score,
      mask: template.mask,
      enabled: true,
      conditions: template.conditions.map(condition => ({
        id: this.generateId(),
        signalName: condition.signal_name,
        signalId: condition.signal_id,
        bitPosition: condition.bit_position,
        operator: 'OR',
        description: condition.description,
        enabled: true
      }))
    };
  }

  private generateId(): string {
    return Date.now().toString(36) + Math.random().toString(36).substr(2);
  }
}