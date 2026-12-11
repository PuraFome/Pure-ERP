import { Component, signal } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { currencyScale, formatMinorUnits } from '../money';
import { getPublicCatalogCopy } from './public-catalog-translations';

type PublicProduct = { id: string; name: string; description: string; category?: string; imageUrl?: string; price: string; available: boolean };
type PublicCatalog = { slug: string; currency: string; products: PublicProduct[] };

@Component({
  selector: 'app-public-catalog-page',
  standalone: true,
  templateUrl: './public-catalog.page.html',
  styleUrl: './public-catalog.page.scss',
})
export class PublicCatalogPage {
  protected readonly loading = signal(true);
  protected readonly catalog = signal<PublicCatalog | null>(null);
  protected readonly failed = signal(false);
  protected readonly locale = this.readLocale();
  protected readonly copy = getPublicCatalogCopy(this.locale);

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
