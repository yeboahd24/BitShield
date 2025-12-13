import { NgModule } from '@angular/core';
import { RouterModule, Routes } from '@angular/router';
import { DashboardComponent } from './components/dashboard/dashboard.component';
import { EvaluateComponent } from './components/evaluate/evaluate.component';
import { RulesComponent } from './components/rules/rules.component';
import { HealthComponent } from './components/health/health.component';
import { RuleBuilderComponent } from './components/rule-builder/rule-builder.component';

const routes: Routes = [
  { path: '', redirectTo: '/dashboard', pathMatch: 'full' },
  { path: 'dashboard', component: DashboardComponent },
  { path: 'evaluate', component: EvaluateComponent },
  { path: 'rules', component: RulesComponent },
  { path: 'rule-builder', component: RuleBuilderComponent },
  { path: 'health', component: HealthComponent },
  { path: '**', redirectTo: '/dashboard' }
];

@NgModule({
  imports: [RouterModule.forRoot(routes)],
  exports: [RouterModule]
})
export class AppRoutingModule { }