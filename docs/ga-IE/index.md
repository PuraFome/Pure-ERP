---
title: Pure ERP — doiciméadacht an MVP
layout: default
lang: ga-IE
---

{% include docs-controls.html locale="ga-IE" language_label="Teanga" theme_label="Téama" system_label="Córas" light_label="Solas" dark_label="Dorcha" %}

# Pure ERP

Míníonn an leathanach seo na gnéithe atá ag obair cheana, na tagairtí cód a bhaineann leo agus an obair atá fágtha don MVP. Taispeánann na scáileáin an feidhmchlár le sonraí samplacha.

## Staid reatha

- **Bunús agus rochtain:** Go, Connect, Protocol Buffers, Angular Material agus CockroachDB le TLS. Logáil isteach, siopa a roghnú tar éis an pasfhocal a fhíorú, ballraíocht a athsheiceáil, TOTP éigeantach do riarthóirí agus ceadanna á bhfíorú ag an API. Caithfidh 12 charachtar ar a laghad a bheith i bpasfhocail nua. Níl cuirí ná athshocrú pasfhocail ar fáil fós; beidh SMTP inchumraithe.
- **Catagóirí agus táirgí:** catagóirí a chruthú agus a chur in eagar; táirgí a chuardach, a chur in eagar, a ghníomhachtú agus a dhíghníomhachtú. Tá praghas díola riachtanach, fiú más nialas é. Íomhánna JPG, PNG agus WebP suas le 5 MB. Cuirtear athruithe san iniúchadh.
- **Stoc:** iarmhéid tosaigh, earraí isteach, coigeartú bunaithe ar chomhaireamh fisiciúil, mórleabhar gluaiseachta do-athraithe, stair agus réiteach. Tá riarthóir riachtanach chun an stoc a laghdú; diúltaítear d’iarmhéid diúltach. Cosnaíonn eochracha idempotency scríbhinní.
- **Cláir airgid:** cláraíonn an riarthóir na teirminéil fhisiciúla sna Socruithe. Is féidir le riarthóirí agus díoltóirí teirminéil ghníomhacha a fheiceáil agus seisiún a oscailt nó a dhúnadh. Ní cheadaítear ach seisiún oscailte amháin in aghaidh an teirminéil. Ní féidir ach le riarthóir breisiú nó aistarraingt a thaifeadadh go díreach. Is féidir leis an díoltóir breisiú nó aistarraingt a iarraidh; ceadaíonn nó diúltaíonn an riarthóir don iarratas. Cuireann iarratas ar feitheamh cosc ar dhúnadh an chláir.
- **Comhéadan:** na bealaí `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` agus `/cash`. Tá 25 locale san aip: 24 theanga oifigiúla an AE agus Portaingéilis na Brasaíle. Leanann an téama socrú an chórais mar réamhshocrú; is féidir solas nó dorcha a roghnú agus an rogha a shábháil.

**Tagairtí cód:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Scáileáin

{% include docs-screenshot.html locale="ga-IE" screen="categories" alt="Catagóirí" light_label="Solas" dark_label="Dorcha" %}

{% include docs-screenshot.html locale="ga-IE" screen="products" alt="Táirgí" light_label="Solas" dark_label="Dorcha" %}

{% include docs-screenshot.html locale="ga-IE" screen="inventory" alt="Stoc" light_label="Solas" dark_label="Dorcha" %}

{% include docs-screenshot.html locale="ga-IE" screen="cash-registers" alt="Teirminéil airgid" light_label="Solas" dark_label="Dorcha" %}

{% include docs-screenshot.html locale="ga-IE" screen="cash-session" alt="Seisiún airgid oscailte" light_label="Solas" dark_label="Dorcha" %}

{% include docs-screenshot.html locale="ga-IE" screen="sales" alt="Scáileán díolacháin" light_label="Solas" dark_label="Dorcha" %}

Is féidir le haisíocaíocht a bheith páirteach nó iomlán. Ní chuirtear ar ais sa stoc ach earraí atá ceadaithe lena n-athdhíol; ní sháraíonn an aisíocaíocht na híocaíochtaí a fuarthas agus teastaíonn cead riarthóra.

Déantar díolacháin a thaifeadadh i seisiún cláir oscailte. Is féidir íocaíochtaí a roinnt; ní doiciméad cánach é an admháil.

## Tástálacha agus teorainneacha

Ritheann CI tástálacha Go, aonaid Angular agus Playwright. Úsáideann na tástálacha brabhsálaí API bréige; ní chruthaíonn siad idirbhearta CockroachDB ná fíorú cánach. Tá tástálacha díolacháin chomhthráthacha, seiceálacha ionsaitheacha ar aonrú tionóntaí agus athchóiriú cúltaca fós le déanamh. Tá tomhas uathoibríoch codarsnachta WCAG 2.2 AA ar iarraidh freisin.

Ní athraíonn díolacháin iarmhéid an chláir airgid fós. Cuirtear cosc ar dhúnadh má tá comhaireamh na ndoiciméad cánach gan réiteach os cionn náid, ach ní nuashonraíonn an sreabhadh díolacháin/doiciméad atá beartaithe an comhaireamh fós. Tá NFC-e na Brasaíle agus fógra do thíortha eile beartaithe, ach níl siad curtha i bhfeidhm.

## Plean reatha an MVP

1. Díolacháin agus stádas cánach a nascadh le hiarmhéid agus dúnadh an chláir; tá iarratais agus ceadú ar fáil cheana.
2. Díolacháin inmheánacha le ciseán, praghsáil ar an bhfreastalaí, íocaíochtaí roinnte, idempotency agus laghdú stoic adamhach.
3. Tá aisíocaíochtaí curtha i bhfeidhm san API agus ar `/sales`: taifeadtar an chúis agus na cainníochtaí lena n-athdhíol nó lena ndiúscairt; ní fhéadfaidh ach riarthóir aisíocaíocht suas le híocaíochtaí a fuarthas a cheadú.
4. NFC-e samhail 65 sa Bhrasaíl: sonraí cánach fíoraithe ag cuntasóir, deimhniú agus CSC cosanta, XML a ghiniúint agus a shíniú, tástáil homologação i São Paulo, freagraí/diúltuithe SEFAZ, XML/prótacal a stóráil, DANFE le QR, cealú agus nós imeachta teagmhais a cheadaíonn an stát.
5. I dtíortha eile, taispeáin go bhfuil eisiúint cánach á forbairt agus coinnigh an ghné díchumasaithe; déan measúnú ar chomhtháthuithe náisiúnta tar éis an MVP.
6. Catalóg phoiblí shofhreagrach agus scuaine inmheánach d’iarratais athstocála.
7. Painéal, tuarascálacha díolacháin/cláir airgid/stoic, CSV a iompórtáil agus a easpórtáil, cuirí agus athshocrú pasfhocail le SMTP inchumraithe.
8. Roimh sheoladh, tástáil comhthráthacht agus aonrú, athbhreithnigh aistriúcháin agus inrochtaineacht, cruthaigh cúltaca/athchóiriú agus bailíochtaigh príobháideachas agus nósanna imeachta cánach na Brasaíle.

[Teangacha oifigiúla an AE](https://european-union.europa.eu/principles-countries-history/languages_en) · [Cód foinse](https://github.com/PuraFome/Pure-ERP) · [Príomhdhoiciméadacht i bPortaingéilis na Brasaíle]({{ '/' | relative_url }})


