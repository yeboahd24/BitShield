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
  displayedColumns: string[] = ['name', 'description', 'risk_score', 'enabled', 'created_at', 'actions'];
  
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
      description: ['', [Validators.required, Validators.maxLength(500)]],
      conditions: ['', Validators.required],
      risk_score: [0, [Validators.required, Validators.min(0), Validators.max(100)]],
      enabled: [true]
    });
  }

  ngOnInit() {
    this.loadRules();
  }

  loadRules() {
    this.loading = true;
    this.error = null;

    this.apiService.listRules(undefined, this.pageSize, this.pageIndex * this.pageSize).subscribe({
      next: (response) => {
        this.rules = response.rules || [];
        this.totalRules = response.total || 0;
        this.loading = false;
      },
      error: (error) => {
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
      risk_score: 10
    });
  }

  editRule(rule: Rule) {
    this.editingRule = rule;
    this.showForm = true;
    this.ruleForm.patchValue({
      name: rule.name,
      description: rule.description,
      conditions: rule.conditions,
      risk_score: rule.risk_score,
      enabled: rule.enabled
    });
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

  // Sample rule conditions for help
  sampleConditions = [
    'amount > 1000',
    'country != "US" && amount > 500',
    'user_blacklisted == true',
    'transaction_count_24h > 10',
    'amount > 1000 || (country in ["RU", "CN"] && amount > 100)'
  ];

  insertSampleCondition(condition: string) {
    this.ruleForm.patchValue({
      conditions: condition
    });
  }
}