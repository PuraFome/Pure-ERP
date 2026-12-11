---
title: Pure ERP — MVP-dokumentaatio
layout: default
lang: fi-FI
---

{% include docs-controls.html locale="fi-FI" language_label="Kieli" theme_label="Teema" system_label="Järjestelmä" light_label="Vaalea" dark_label="Tumma" %}

# Pure ERP

Tämä sivu kertoo, mitä ERP-järjestelmässä toimii nyt, mistä toteutuksen löytää ja mitä MVP:stä vielä puuttuu. Kuvissa näkyy käyttöliittymä esimerkkitiedoilla, ja linkit vievät lähdekoodiin.

## Toteutettu tähän mennessä

- **Perusta ja käyttöoikeudet:** Go, Connect, Protocol Buffers, Angular Material ja TLS-suojattu CockroachDB. Kirjautuminen, myymälän valinta salasanan tarkistuksen jälkeen, jäsenyyden uusi tarkistus, ylläpitäjien pakollinen TOTP sekä API:n tekemät oikeustarkistukset. Uudessa salasanassa on oltava vähintään 12 merkkiä. Kutsut ja salasanan palautus puuttuvat; SMTP:stä tehdään määritettävä.
- **Kategoriat ja tuotteet:** kategorioiden luonti ja muokkaus; tuotteiden haku, muokkaus, aktivointi ja käytöstä poisto. Myyntihinta on pakollinen, myös nolla. JPG-, PNG- ja WebP-kuvien enimmäiskoko on 5 Mt. Muutokset tallentuvat auditointiin.
- **Varasto:** alkusaldo, manuaaliset vastaanotot, fyysiseen laskentaan perustuvat korjaukset, muuttumaton tapahtumakirja, historia ja täsmäytys. Saldoa pienentävä korjaus vaatii ylläpitäjän, eikä negatiivista saldoa sallita. Kirjoituksia suojaavat idempotenssiavaimet.
- **Kassat ja istunnot:** ylläpitäjä rekisteröi fyysiset kassat Asetuksissa. Ylläpitäjä ja myyjä näkevät aktiiviset kassat ja voivat avata tai sulkea istunnon. Kullakin kassalla voi olla vain yksi avoin istunto. Vain ylläpitäjä voi kirjata käteislisäyksen tai noston suoraan. Myyjä voi pyytää käteislisäystä tai nostoa, jonka ylläpitäjä hyväksyy tai hylkää. Odottava pyyntö estää kassan sulkemisen.
- **Käyttöliittymä:** reitit ovat `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` ja `/cash`. Sovelluksessa on 25 kieliversiota: EU:n 24 virallista kieltä ja Brasilian portugali. Teema seuraa oletuksena järjestelmää, mutta käyttäjä voi valita myös vaalean tai tumman tilan. Valinta tallennetaan.

**Koodiviitteet:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Näytöt

{% include docs-screenshot.html locale="fi-FI" screen="categories" alt="Kategoriat" light_label="Vaalea" dark_label="Tumma" %}

{% include docs-screenshot.html locale="fi-FI" screen="products" alt="Tuotteet" light_label="Vaalea" dark_label="Tumma" %}

{% include docs-screenshot.html locale="fi-FI" screen="inventory" alt="Varasto" light_label="Vaalea" dark_label="Tumma" %}

{% include docs-screenshot.html locale="fi-FI" screen="cash-registers" alt="Fyysiset kassapäätteet" light_label="Vaalea" dark_label="Tumma" %}

{% include docs-screenshot.html locale="fi-FI" screen="cash-session" alt="Avoin kassaistunto" light_label="Vaalea" dark_label="Tumma" %}

{% include docs-screenshot.html locale="fi-FI" screen="sales" alt="Myyntinäkymä" light_label="Vaalea" dark_label="Tumma" %}

Palautus voi olla osittainen tai kokonainen. Varastoon palautetaan vain jälleenmyyntiin hyväksytyt tuotteet; hyvitys rajataan saatuihin maksuihin ja vaatii ylläpitäjän hyväksynnän.

Myynti kirjataan avoimeen kassavuoroon. Maksut voi jakaa; kuitti ei ole verotosite.

## Testaus ja rajat

CI suorittaa Go-testit, Angular-yksikkötestit ja Playwright-testit. Selaintestit käyttävät API-mockia; ne eivät todenna CockroachDB:n transaktioita eivätkä oikeaa veroviranomaisen hyväksyntää. Samanaikaisen myynnin testit, tenant-eristyksen hyökkäystestit ja varmuuskopion palautus puuttuvat. WCAG 2.2 AA -kontrastin automaattinen mittaus on myös tekemättä.

Myynnit eivät vielä muuta kassan saldoa. Palvelu estää sulkemisen, jos ratkaisemattomien verotositteiden laskuri on yli nollan, mutta tuleva myynti- ja tositetapahtumien käsittely ei vielä päivitä laskuria. Brasilian NFC-e ja muille maille näytettävä ilmoitus ovat suunnitteilla, eivät toteutettuja.

## MVP:n tämänhetkinen suunnitelma

1. Kytke myynnit ja verotilat kassan saldoon ja sulkemiseen; pyynnöt ja hyväksynnät toimivat jo.
2. Toteuta sisäinen myynti ostoskorilla, palvelimen laskemalla hinnalla, jaetuilla maksuilla, idempotenssilla ja atomisella varaston vähennyksellä.
3. Palautukset on toteutettu API:ssa ja `/sales`-näkymässä: syy sekä jälleenmyyntiin tai hävikkiin menevät määrät tallennetaan; vain ylläpitäjä hyväksyy saatujen maksujen suuruisen hyvityksen.
4. Toteuta Brasilian NFC-e-malli 65: kirjanpitäjän vahvistamat verotiedot, suojattu varmenne ja CSC, XML:n muodostus ja allekirjoitus, ensimmäinen testi São Paulossa, SEFAZ-vastaukset ja hylkäykset, XML:n ja protokollan säilytys, QR-koodillinen DANFE, peruutus ja osavaltion sallima varamenettely.
5. Näytä muissa maissa, että verotositteiden käsittely on kehitteillä, ja pidä toiminto pois käytöstä; arvioi maiden integraatiot MVP:n jälkeen.
6. Julkaise responsiivinen julkinen luettelo ja sisäinen jono saatavuuspyynnöille.
7. Lisää koontinäyttö, myynti-/kassa-/varastoraportit, CSV-tuonti ja -vienti, kutsut ja salasanan palautus määritettävällä SMTP:llä.
8. Ennen julkaisua testaa rinnakkaisuus ja eristys, tarkista käännökset ja saavutettavuus, osoita varmuuskopiointi ja palautus sekä vahvista tietosuoja- ja veromenettelyt.

[EU:n virallinen kieliluettelo](https://european-union.europa.eu/principles-countries-history/languages_en) · [Lähdekoodi](https://github.com/PuraFome/Pure-ERP) · [Päädokumentaatio Brasilian portugaliksi]({{ '/' | relative_url }})


