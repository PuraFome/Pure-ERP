import { Component, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute } from '@angular/router';
import { currencyScale, formatMinorUnits } from '../money';
import { getPublicCatalogCopy } from './public-catalog-translations';
import { getCatalogRequestFormMessage } from './catalog-request-translations';

type PublicProduct = { id: string; name: string; description: string; category?: string; imageUrl?: string; price: string; available: boolean };
type PublicPrivacyNotice = { controllerName?: string; privacyContact?: string; noticeUrl?: string; noticeVersion?: string; effectiveAt?: string; requestEnabled: boolean };
type PublicCatalog = { slug: string; currency: string; products: PublicProduct[]; privacyNotice?: PublicPrivacyNotice };

@Component({
  selector: 'app-public-catalog-page',
  standalone: true,
  imports: [FormsModule],
  templateUrl: './public-catalog.page.html',
  styleUrl: './public-catalog.page.scss',
})
export class PublicCatalogPage {
  protected readonly loading = signal(true);
  protected readonly catalog = signal<PublicCatalog | null>(null);
  protected readonly failed = signal(false);
  protected readonly locale = this.readLocale();
  protected readonly copy = getPublicCatalogCopy(this.locale);
  protected readonly requestOpenFor = signal('');
  protected readonly requestBusy = signal(false);
  protected readonly requestSucceeded = signal(false);
  protected readonly requestFailed = signal(false);
  protected requestName = '';
  protected requestContact = '';
  protected requestQuantity = '1';
  private requestIdempotencyKey = '';

  constructor(route: ActivatedRoute) {
    const slug = route.snapshot.paramMap.get('slug') ?? '';
    void this.load(slug);
  }

  protected price(value: string, currency: string): string {
    const scale = currencyScale(currency, this.locale);
    const [whole, fraction = ''] = value.split('.');
    if (!/^\d+$/.test(whole) || !/^\d*$/.test(fraction) || fraction.length > scale) return value;
    const minor = BigInt(whole) * (10n ** BigInt(scale)) + BigInt((fraction + '0'.repeat(scale)).slice(0, scale) || '0');
    return formatMinorUnits(minor, currency, this.locale);
  }

  protected requestMessage(key: Parameters<typeof getCatalogRequestFormMessage>[1]): string {
    return getCatalogRequestFormMessage(this.locale, key);
  }

  protected requestsEnabled(): boolean { return this.catalog()?.privacyNotice?.requestEnabled === true; }

  protected requestValid(): boolean {
    const quantity = Number(this.requestQuantity);
    return !!this.requestName.trim() && !!this.requestContact.trim()
      && Number.isSafeInteger(quantity) && quantity >= 1;
  }

  protected toggleRequest(productId: string): void {
    if (!this.requestsEnabled()) return;
    if (this.requestOpenFor() === productId) {
      this.requestOpenFor.set('');
      return;
    }
    this.requestOpenFor.set(productId);
    this.requestName = '';
    this.requestContact = '';
    this.requestQuantity = '1';
    this.requestIdempotencyKey = crypto.randomUUID();
    this.requestSucceeded.set(false);
    this.requestFailed.set(false);
  }

  protected async submitRequest(product: PublicProduct): Promise<void> {
    const notice = this.catalog()?.privacyNotice;
    const quantity = Number(this.requestQuantity);
    if (!notice?.requestEnabled || !notice.noticeVersion || !this.requestIdempotencyKey
      || !this.requestName.trim() || !this.requestContact.trim() || !Number.isSafeInteger(quantity) || quantity < 1) return;
    this.requestBusy.set(true);
    this.requestFailed.set(false);
    try {
      await fetch('/api/csrf', { credentials: 'same-origin' });
      const csrfToken = document.cookie.split('; ')
        .find(cookie => cookie.startsWith('__Host-pure-erp-csrf='))?.split('=').slice(1).join('=');
      const headers = new Headers({ 'Content-Type': 'application/json', 'Idempotency-Key': this.requestIdempotencyKey });
      if (csrfToken) headers.set('X-CSRF-Token', decodeURIComponent(csrfToken));
      const response = await fetch(`/api/public/catalog/${encodeURIComponent(this.catalog()?.slug ?? '')}/requests`, {
        method: 'POST', credentials: 'same-origin', headers,
        body: JSON.stringify({
          productId: product.id,
          quantity,
          customerName: this.requestName.trim(),
          contact: this.requestContact.trim(),
          noticeVersion: notice.noticeVersion,
        }),
      });
      if (!response.ok) throw new Error('request failed');
      this.requestSucceeded.set(true);
      this.requestName = '';
      this.requestContact = '';
      this.requestIdempotencyKey = '';
    } catch {
      this.requestFailed.set(true);
    } finally {
      this.requestBusy.set(false);
    }
  }

  private async load(slug: string): Promise<void> {
    try {
      const response = await fetch(`/api/public/catalog/${encodeURIComponent(slug)}`, { credentials: 'same-origin' });
      if (!response.ok) throw new Error('catalog unavailable');
      this.catalog.set(await response.json() as PublicCatalog);
    } catch {
      this.failed.set(true);
    } finally {
      this.loading.set(false);
    }
  }

  private readLocale(): string {
    if (typeof window === 'undefined') return 'pt-BR';
    return new URLSearchParams(window.location.search).get('locale') || window.localStorage.getItem('pure-erp.locale') || 'pt-BR';
  }
}
