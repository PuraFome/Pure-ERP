import { Component } from '@angular/core';
import { getFiscalProfileMessage } from '../settings/fiscal-profile-translations';
import { getSalesMessage } from '../sales/sales-translations';
import { getFiscalDemoMessage } from './fiscal-demo-translations';

@Component({
  selector: 'app-fiscal-demo-page',
  standalone: true,
  templateUrl: './fiscal-demo.page.html',
  styleUrl: './fiscal-demo.page.scss',
})
export class FiscalDemoPage {
  private readonly locale = this.readLocale();

  protected message(key: Parameters<typeof getFiscalDemoMessage>[1]): string {
    return getFiscalDemoMessage(this.locale, key);
  }

  protected companyLabel(): string {
    return getFiscalProfileMessage(this.locale, 'companyName');
  }

  protected taxIdLabel(): string {
    return getFiscalProfileMessage(this.locale, 'taxId');
  }

  protected totalLabel(): string {
    return getSalesMessage(this.locale, 'total');
  }

  private readLocale(): string {
    const requested = new URLSearchParams(window.location.search).get('locale')
      ?? window.localStorage.getItem('pure-erp.locale')
      ?? 'pt-BR';
    return requested;
  }
}
