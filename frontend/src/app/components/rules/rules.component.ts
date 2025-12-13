import { Component, OnInit } from '@angular/core';
import { FormBuilder, FormGroup, Validators } from '@angular/forms';
import { ApiService, Rule, CreateRuleRequest, UpdateRuleRequest } from '../../services/api.service';
import { MatSnackBar } from '@angular/material/snack-bar';

@Component({
  selector: 'app-rules',
  templateUrl: './rules.component.html',
  styleUrls: ['./rules.component.css']
})
export class RulesComponent implements OnInit {
  rules: Rule[] = [];
  loading = false;
  error: string | null = null;
  
  // Form for creating/editing rules
  ruleForm: FormGroup;
  editingRule: Rule | null = null;
  showForm = false;

  // Table configuration
  displayedColumns: string[] = ['name', 'mask', 'severity', 'score', 'enabled', 'created_at', 'actions'];
  
  // Pagination
  pageSize = 10;
  pageIndex = 0;
  totalRules = 0;

  constructor(
    private apiService: ApiService,
    private fb: FormBuilder,
    private snackBar: MatSnackBar
  ) {
    this.ruleForm = this.fb.group({
      name: ['', [Validators.required, Validators.maxLength(100)]],
      description: ['', Validators.maxLength(500)],
      mask: [0, [Validators.required, Validators.min(0)]],
      severity: ['medium', Validators.required],
      score: [30, [Validators.required, Validators.min(0)]],
      enabled: [true]
    });
  }

  ngOnInit() {
    this.loadRules();
  }

  loadRules() {
    this.loading = true;
    this.error = null;
    console.log('Loading rules...');

    this.apiService.listRules(undefined, this.pageSize, this.pageIndex * this.pageSize).subscribe({
      next: (response) => {
        console.log('Rules API response:', response);
        this.rules = Array.isArray(response) ? response : [];
        this.totalRules = this.rules.length;
        console.log('Processed rules:', this.rules);
        this.loading = false;
      },
      error: (error) => {
        console.error('Rules API error:', error);
        this.error = error.message;
        this.loading = false;
      }
    });
  }

  onPageChange(event: any) {
    this.pageIndex = event.pageIndex;
    this.pageSize = event.pageSize;
    this.loadRules();
  }

  showCreateForm() {
    this.editingRule = null;
    this.showForm = true;
    this.ruleForm.reset({
      enabled: true,
      severity: 'medium',
      score: 30,
      mask: 0
    });
  }

  editRule(rule: Rule) {
    console.log('Editing rule:', rule);
    this.editingRule = rule;
    this.showForm = true;
    console.log('showForm set to:', this.showForm);
    this.ruleForm.patchValue({
      name: rule.name,
      description: rule.description || '',
      mask: rule.mask || 0,
      severity: rule.severity || 'medium',
      score: rule.score || 30,
      enabled: rule.enabled
    });
    console.log('Form patched with values:', this.ruleForm.value);
  }

  cancelEdit() {
    this.showForm = false;
    this.editingRule = null;
    this.ruleForm.reset();
  }

  saveRule() {
    if (this.ruleForm.valid) {
      const formValue = this.ruleForm.value;
      
      if (this.editingRule) {
        // Update existing rule
        const updateRequest: UpdateRuleRequest = formValue;
        this.apiService.updateRule(this.editingRule.id, updateRequest).subscribe({
          next: () => {
            this.snackBar.open('Rule updated successfully', 'Close', { duration: 3000 });
            this.loadRules();
            this.cancelEdit();
          },
          error: (error) => {
            this.snackBar.open(`Error updating rule: ${error.message}`, 'Close', { duration: 5000 });
          }
        });
      } else {
        // Create new rule
        const createRequest: CreateRuleRequest = formValue;
        this.apiService.createRule(createRequest).subscribe({
          next: () => {
            this.snackBar.open('Rule created successfully', 'Close', { duration: 3000 });
            this.loadRules();
            this.cancelEdit();
          },
          error: (error) => {
            this.snackBar.open(`Error creating rule: ${error.message}`, 'Close', { duration: 5000 });
          }
        });
      }
    }
  }

  toggleRuleStatus(rule: Rule) {
    const updateRequest: UpdateRuleRequest = {
      name: rule.name,
      mask: rule.mask,
      severity: rule.severity,
      score: rule.score,
      description: rule.description,
      enabled: !rule.enabled
    };

    this.apiService.updateRule(rule.id, updateRequest).subscribe({
      next: () => {
        this.snackBar.open(
          `Rule ${rule.enabled ? 'disabled' : 'enabled'} successfully`, 
          'Close', 
          { duration: 3000 }
        );
        this.loadRules();
      },
      error: (error) => {
        this.snackBar.open(`Error updating rule: ${error.message}`, 'Close', { duration: 5000 });
      }
    });
  }

  formatDate(dateString: string): string {
    return new Date(dateString).toLocaleDateString();
  }

  getRiskScoreClass(score: number): string {
    if (score <= 30) return 'risk-low';
    if (score <= 70) return 'risk-medium';
    return 'risk-high';
  }

  // Sample bitmask values for help
  sampleMasks = [
    { name: 'NEW_DEVICE', value: 1, description: 'New device detected' },
    { name: 'HIGH_AMOUNT', value: 2, description: 'Amount > $1000' },
    { name: 'FOREIGN_IP', value: 4, description: 'Foreign IP address' },
    { name: 'RETRY_COUNT', value: 8, description: 'Failed attempts > 3' },
    { name: 'ODD_HOUR', value: 16, description: 'Transaction 2-5 AM' },
    { name: 'BLACKLISTED', value: 32, description: 'Email on blacklist' },
    { name: 'VPN_IP', value: 64, description: 'VPN detected' },
    { name: 'MULTIPLE_CARDS', value: 128, description: 'Multiple cards used' }
  ];

  insertSampleMask(value: number) {
    this.ruleForm.patchValue({
      mask: value
    });
  }
}