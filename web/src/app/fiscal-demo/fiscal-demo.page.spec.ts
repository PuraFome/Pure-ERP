import { TestBed } from '@angular/core/testing';
import { FiscalDemoPage } from './fiscal-demo.page';
import { fiscalDemoLocales, getFiscalDemoMessage, hasFiscalDemoLocale } from './fiscal-demo-translations';

describe('route /fiscal-demo', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({ imports: [FiscalDemoPage] }).compileComponents();
  });

  it('renders only an explicitly fictional sample and has no issuance actions', () => {
    const fixture = TestBed.createComponent(FiscalDemoPage);
    fixture.detectChanges();
    const root = fixture.nativeElement as HTMLElement;

    expect(root.textContent).toContain(getFiscalDemoMessage('pt-BR', 'warningText'));
    expect(root.textContent).toContain('DEMO-NFCE-2026-0001');
    expect(root.textContent).toContain('00.000.000/0000-00');
    expect(root.textContent).toContain('DEMO-KEY-NOT-VALID');
    expect(root.textContent).toContain(getFiscalDemoMessage('pt-BR', 'sampleStatus'));
    expect(root.querySelectorAll('button')).toHaveLength(0);
  });

  it('provides complete copy for all supported locales', () => {
    expect(fiscalDemoLocales()).toHaveLength(25);
    for (const locale of fiscalDemoLocales()) {
      expect(hasFiscalDemoLocale(locale), locale).toBe(true);
      for (const key of ['title','intro','warningTitle','warningText','exampleTitle','sampleStatus','accessKey'] as const) {
        expect(getFiscalDemoMessage(locale, key), `${locale}.${key}`).toBeTruthy();
      }
    }
  });
});
