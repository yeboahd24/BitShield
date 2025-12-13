import { Component, OnInit } from '@angular/core';
import { ApiService, RuleTemplate, RiskAssessment, BitmaskValidation } from '../../services/api.service';
import { RuleTemplatesService } from './rule-templates.service';

export interface FraudSignal {
  id: number;
  name: string;
  bit_position: number;
  description: string;
  enabled: boolean;
}

export interface RuleCondition {
  id: string;
  signalName: string;
  signalId: number;
  bitPosition: number;
  operator: 'AND' | 'OR';
  description: string;
  enabled: boolean;
}

export interface RuleGroup {
  id: string;
  operator: 'AND' | 'OR';
  conditions: RuleCondition[];
  groups: RuleGroup[];
}

export interface CustomRule {
  name: string;
  description: string;
  severity: 'low' | 'medium' | 'high' | 'critical';
  score: number;
  enabled: boolean;
  rootGroup: RuleGroup;
  mask: number; // Calculated bitmask
}

@Component({
  selector: 'app-rule-builder',
  templateUrl: './rule-builder.component.html',
  styleUrls: ['./rule-builder.component.css']
})
export class RuleBuilderComponent implements OnInit {
  availableSignals: FraudSignal[] = [];
  currentRule: CustomRule = {
    name: '',
    description: '',
    severity: 'medium',
    score: 50,
    enabled: true,
    rootGroup: {
      id: 'root',
      operator: 'OR',
      conditions: [],
      groups: []
    },
    mask: 0
  };

  severityOptions = [
    { value: 'low', label: 'Low Risk', color: '#4CAF50', scoreRange: '1-25' },
    { value: 'medium', label: 'Medium Risk', color: '#FF9800', scoreRange: '26-50' },
    { value: 'high', label: 'High Risk', color: '#FF5722', scoreRange: '51-75' },
    { value: 'critical', label: 'Critical Risk', color: '#F44336', scoreRange: '76-100' }
  ];

  draggedSignal: FraudSignal | null = null;
  isDragOver = false;
  previewMask = 0;

  // New properties for advanced features
  ruleTemplates: RuleTemplate[] = [];
  selectedTemplate: RuleTemplate | null = null;
  showTemplates = false;
  showBitmaskEditor = false;
  manualBitmask = 0;
  riskAssessment: RiskAssessment | null = null;
  bitmaskValidation: BitmaskValidation | null = null;
  isSaving = false;
  saveSuccess = false;
  saveError: string | null = null;

  constructor(
    private apiService: ApiService,
    private templatesService: RuleTemplatesService
  ) {}

  ngOnInit(): void {
    this.loadAvailableSignals();
    this.loadRuleTemplates();
  }

  loadAvailableSignals(): void {
    this.apiService.getSignals().subscribe({
      next: (signals) => {
        this.availableSignals = signals;
      },
      error: (error) => {
        console.error('Failed to load signals:', error);
        // Fallback to hardcoded signals
        this.availableSignals = [
          { id: 1, name: 'NEW_DEVICE', bit_position: 0, description: 'New or unrecognized device', enabled: true },
          { id: 2, name: 'HIGH_AMOUNT', bit_position: 1, description: 'Transaction amount > $1000', enabled: true },
          { id: 3, name: 'FOREIGN_IP', bit_position: 2, description: 'IP from foreign country', enabled: true },
          { id: 4, name: 'RETRY_COUNT', bit_position: 3, description: 'Failed attempts > 3', enabled: true },
          { id: 5, name: 'ODD_HOUR', bit_position: 4, description: 'Transaction between 2-5 AM', enabled: true },
          { id: 6, name: 'BLACKLISTED', bit_position: 5, description: 'Email on blacklist', enabled: true },
          { id: 7, name: 'VPN_IP', bit_position: 6, description: 'VPN detected', enabled: true },
          { id: 8, name: 'MULTIPLE_CARDS', bit_position: 7, description: 'Multiple cards used', enabled: true }
        ];
      }
    });
  }

  // Drag and Drop handlers
  onSignalDragStart(event: DragEvent, signal: FraudSignal): void {
    this.draggedSignal = signal;
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'copy';
      event.dataTransfer.setData('text/plain', signal.name);
    }
  }

  onDropZoneDragOver(event: DragEvent): void {
    event.preventDefault();
    this.isDragOver = true;
    this.calculatePreviewMask();
  }

  onDropZoneDragLeave(): void {
    this.isDragOver = false;
    this.previewMask = 0;
  }

  onDropSignal(event: DragEvent, group: RuleGroup): void {
    event.preventDefault();
    this.isDragOver = false;
    
    if (this.draggedSignal) {
      this.addConditionToGroup(group, this.draggedSignal);
      this.draggedSignal = null;
    }
  }

  addConditionToGroup(group: RuleGroup, signal: FraudSignal): void {
    const condition: RuleCondition = {
      id: this.generateId(),
      signalName: signal.name,
      signalId: signal.id,
      bitPosition: signal.bit_position,
      operator: 'OR',
      description: signal.description,
      enabled: true
    };

    group.conditions.push(condition);
    this.calculateRuleMask();
  }

  removeCondition(group: RuleGroup, conditionId: string): void {
    group.conditions = group.conditions.filter(c => c.id !== conditionId);
    this.calculateRuleMask();
  }

  addGroup(parentGroup: RuleGroup): void {
    const newGroup: RuleGroup = {
      id: this.generateId(),
      operator: 'AND',
      conditions: [],
      groups: []
    };
    parentGroup.groups.push(newGroup);
  }

  removeGroup(parentGroup: RuleGroup, groupId: string): void {
    parentGroup.groups = parentGroup.groups.filter(g => g.id !== groupId);
    this.calculateRuleMask();
  }

  toggleGroupOperator(group: RuleGroup): void {
    group.operator = group.operator === 'AND' ? 'OR' : 'AND';
    this.calculateRuleMask();
  }

  toggleConditionOperator(condition: RuleCondition): void {
    condition.operator = condition.operator === 'AND' ? 'OR' : 'AND';
    this.calculateRuleMask();
  }

  calculateRuleMask(): void {
    this.currentRule.mask = this.calculateGroupMask(this.currentRule.rootGroup);
  }

  calculateGroupMask(group: RuleGroup): number {
    let mask = 0;

    // Calculate mask for conditions in this group
    if (group.conditions.length > 0) {
      if (group.operator === 'OR') {
        // OR: Set bits for all conditions
        for (const condition of group.conditions) {
          if (condition.enabled) {
            mask |= (1 << condition.bitPosition);
          }
        }
      } else {
        // AND: This is more complex, requires all conditions to be true
        // For now, we'll use OR logic and document the limitation
        for (const condition of group.conditions) {
          if (condition.enabled) {
            mask |= (1 << condition.bitPosition);
          }
        }
      }
    }

    // Recursively calculate masks for nested groups
    for (const nestedGroup of group.groups) {
      const nestedMask = this.calculateGroupMask(nestedGroup);
      if (group.operator === 'OR') {
        mask |= nestedMask;
      } else {
        mask &= nestedMask;
      }
    }

    return mask;
  }

  calculatePreviewMask(): void {
    if (this.draggedSignal) {
      this.previewMask = this.currentRule.mask | (1 << this.draggedSignal.bit_position);
    }
  }

  setSeverity(value: string): void {
    this.currentRule.severity = value as 'low' | 'medium' | 'high' | 'critical';
    this.onSeverityChange();
  }

  onSeverityChange(): void {
    const severityScores = { low: 25, medium: 50, high: 75, critical: 100 };
    this.currentRule.score = severityScores[this.currentRule.severity];
  }

  saveRule(): void {
    if (!this.isRuleValid() || this.isSaving) {
      return;
    }

    this.isSaving = true;
    this.saveError = null;
    this.saveSuccess = false;

    const ruleRequest = {
      name: this.currentRule.name.trim(),
      mask: this.currentRule.mask,
      severity: this.currentRule.severity,
      score: this.currentRule.score,
      description: this.currentRule.description.trim(),
      enabled: this.currentRule.enabled
    };

    this.apiService.createRule(ruleRequest).subscribe({
      next: (rule) => {
        console.log('Rule created successfully:', rule);
        this.saveSuccess = true;
        this.isSaving = false;
        
        setTimeout(() => {
          this.saveSuccess = false;
          this.performReset();
        }, 3000);
      },
      error: (error) => {
        console.error('Failed to create rule:', error);
        this.saveError = 'Failed to save rule. Please try again.';
        this.isSaving = false;
      }
    });
  }

  isRuleValid(): boolean {
    const hasName = this.currentRule.name.trim().length > 0;
    const hasConditions = this.hasConditions(this.currentRule.rootGroup);
    const hasMask = this.currentRule.mask > 0;
    
    return hasName && hasConditions && hasMask;
  }

  hasConditions(group: RuleGroup): boolean {
    return group.conditions.length > 0 || 
           group.groups.some(g => this.hasConditions(g));
  }

  resetRule(): void {
    if (this.hasConditions(this.currentRule.rootGroup)) {
      if (confirm('Are you sure you want to reset the rule builder? All progress will be lost.')) {
        this.performReset();
      }
    } else {
      this.performReset();
    }
  }

  generateId(): string {
    return Date.now().toString(36) + Math.random().toString(36).substr(2);
  }

  // Helper methods for template
  getBitPositions(): string {
    if (this.currentRule.mask === 0) return 'None';
    const positions = [];
    for (let i = 0; i < 64; i++) {
      if (this.currentRule.mask & (1 << i)) {
        positions.push(i);
      }
    }
    return positions.join(', ');
  }

  getBinaryRepresentation(): string {
    return this.currentRule.mask.toString(2).padStart(16, '0');
  }

  getPreviewBinaryRepresentation(): string {
    return this.previewMask.toString(2).padStart(16, '0');
  }

  getSeverityColor(severity: string): string {
    const option = this.severityOptions.find(o => o.value === severity);
    return option?.color || '#666';
  }

  // Helper methods for template
  getBitArray(): number[] {
    return [15,14,13,12,11,10,9,8,7,6,5,4,3,2,1,0];
  }

  isBitActive(bit: number): boolean {
    return (this.currentRule.mask & (1 << bit)) > 0;
  }

  isBitPreview(bit: number): boolean {
    return this.isDragOver && (this.previewMask & (1 << bit)) > 0 && (this.currentRule.mask & (1 << bit)) === 0;
  }

  toggleCondition(condition: RuleCondition): void {
    condition.enabled = !condition.enabled;
    this.calculateRuleMask();
  }

  getComplexity(): string {
    const count = this.currentRule.rootGroup.conditions.length;
    return count <= 2 ? 'Simple' : count <= 5 ? 'Medium' : 'Complex';
  }

  // New methods for advanced features
  loadRuleTemplates(): void {
    this.templatesService.getRuleTemplates().subscribe({
      next: (templates) => {
        this.ruleTemplates = templates;
      },
      error: (error) => {
        console.error('Failed to load rule templates:', error);
      }
    });
  }

  toggleTemplates(): void {
    this.showTemplates = !this.showTemplates;
  }

  applyTemplate(template: RuleTemplate): void {
    const appliedRule = this.templatesService.applyTemplate(template);
    
    // Apply template data to current rule
    this.currentRule.name = appliedRule.name + ' (From Template)';
    this.currentRule.description = appliedRule.description;
    this.currentRule.severity = appliedRule.severity;
    this.currentRule.score = appliedRule.score;
    this.currentRule.mask = appliedRule.mask;
    this.currentRule.enabled = appliedRule.enabled;
    
    // Clear existing conditions and add template conditions
    this.currentRule.rootGroup.conditions = appliedRule.conditions;
    
    this.selectedTemplate = template;
    this.showTemplates = false;
    this.calculateRuleMask();
    
    // Assess risk for the template
    this.assessRisk();
  }

  toggleBitmaskEditor(): void {
    this.showBitmaskEditor = !this.showBitmaskEditor;
    this.manualBitmask = this.currentRule.mask;
  }

  applyManualBitmask(): void {
    if (this.manualBitmask >= 0) {
      this.currentRule.mask = this.manualBitmask;
      this.validateBitmask();
      this.showBitmaskEditor = false;
    }
  }

  onManualBitmaskChange(): void {
    if (this.manualBitmask >= 0) {
      this.validateBitmask();
    }
  }

  validateBitmask(): void {
    if (this.manualBitmask > 0) {
      this.apiService.validateBitmask(this.manualBitmask).subscribe({
        next: (validation) => {
          this.bitmaskValidation = validation;
        },
        error: (error) => {
          console.error('Failed to validate bitmask:', error);
        }
      });
    }
  }

  assessRisk(): void {
    const ruleData = {
      mask: this.currentRule.mask,
      conditions: this.currentRule.rootGroup.conditions.length,
      operator: this.currentRule.rootGroup.operator,
      severity: this.currentRule.severity
    };

    this.apiService.assessRuleRisk(ruleData).subscribe({
      next: (assessment) => {
        this.riskAssessment = assessment;
        // Auto-apply suggested score if significantly different
        if (Math.abs(assessment.suggested_score - this.currentRule.score) > 10) {
          this.currentRule.score = assessment.suggested_score;
        }
      },
      error: (error) => {
        console.error('Failed to assess risk:', error);
        // Fallback risk assessment
        this.riskAssessment = {
          risk_level: this.currentRule.severity,
          confidence: 0.7,
          suggested_score: this.currentRule.score,
          warnings: [],
          recommendations: ['Consider testing this rule with historical data'],
          estimated_false_positives: 5,
          estimated_coverage: 85
        };
      }
    });
  }


  // Auto risk assessment when rule changes
  onRuleChange(): void {
    this.calculateRuleMask();
    if (this.currentRule.mask > 0) {
      // Debounce risk assessment
      setTimeout(() => {
        this.assessRisk();
      }, 500);
    }
  }


  // Template categories for organization
  getTemplateCategories(): string[] {
    return this.templatesService.getTemplateCategories();
  }

  getTemplatesByCategory(category: string): RuleTemplate[] {
    return this.ruleTemplates.filter(t => t.category === category);
  }


  private performReset(): void {
    this.currentRule = {
      name: '',
      description: '',
      severity: 'medium',
      score: 50,
      enabled: true,
      rootGroup: {
        id: 'root',
        operator: 'OR',
        conditions: [],
        groups: []
      },
      mask: 0
    };
    
    this.selectedTemplate = null;
    this.riskAssessment = null;
    this.bitmaskValidation = null;
    this.saveSuccess = false;
    this.saveError = null;
    this.showTemplates = false;
    this.showBitmaskEditor = false;
  }

  // Binary utilities for manual editing
  getBinaryArray(): number[] {
    const binary = this.manualBitmask.toString(2).padStart(16, '0');
    return binary.split('').map(bit => parseInt(bit)).reverse();
  }

  toggleBit(position: number): void {
    this.manualBitmask ^= (1 << position);
    this.onManualBitmaskChange();
  }

  isBitSet(bit: number): boolean {
    return (this.manualBitmask & (1 << bit)) !== 0;
  }
}