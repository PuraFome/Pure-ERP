const keys = ['direct','requestTitle','requestSupply','requestWithdrawal','requests','empty','pending','approved','rejected','approve','reject'] as const;
type Key = typeof keys[number];
const rows: Record<string, readonly string[]> = {
  'pt-BR': ['Movimento direto do administrador','Solicitar movimento de caixa','Solicitar suprimento','Solicitar retirada','Solicitações de caixa','Nenhuma solicitação nesta sessão.','Pendente','Aprovada','Rejeitada','Aprovar','Rejeitar'],
  'bg-BG': ['Директно действие на администратор','Заявка за движение в касата','Заяви внасяне','Заяви теглене','Заявки за касата','Няма заявки за тази сесия.','Чака одобрение','Одобрена','Отхвърлена','Одобри','Отхвърли'],
  'hr-HR': ['Izravna radnja administratora','Zatraži blagajničku transakciju','Zatraži uplatu','Zatraži isplatu','Blagajnički zahtjevi','Nema zahtjeva u ovoj sesiji.','Na čekanju','Odobreno','Odbijeno','Odobri','Odbij'],
  'cs-CZ': ['Přímá operace správce','Požádat o pohyb hotovosti','Požádat o vklad','Požádat o výběr','Žádosti o hotovost','V této relaci nejsou žádné žádosti.','Čeká na schválení','Schváleno','Zamítnuto','Schválit','Zamítnout'],
  'da-DK': ['Direkte handling af administrator','Anmod om kassebevægelse','Anmod om indbetaling','Anmod om udbetaling','Kasseanmodninger','Ingen anmodninger i denne session.','Afventer','Godkendt','Afvist','Godkend','Afvis'],
  'nl-NL': ['Directe handeling door beheerder','Kassamutatie aanvragen','Storting aanvragen','Opname aanvragen','Kassaverzoeken','Geen verzoeken in deze sessie.','In afwachting','Goedgekeurd','Afgewezen','Goedkeuren','Afwijzen'],
  'en-GB': ['Direct administrator action','Request a till movement','Request cash supply','Request cash withdrawal','Till requests','No requests in this session.','Pending','Approved','Rejected','Approve','Reject'],
  'et-EE': ['Administraatori otsetoiming','Taotle kassaliikumist','Taotle sissemakset','Taotle väljamakset','Kassataotlused','Selles seansis pole taotlusi.','Ootel','Kinnitatud','Tagasi lükatud','Kinnita','Lükka tagasi'],
  'fi-FI': ['Ylläpitäjän suora kirjaus','Pyydä kassasiirtoa','Pyydä käteislisäystä','Pyydä käteisnostoa','Kassapyynnöt','Tässä istunnossa ei ole pyyntöjä.','Odottaa','Hyväksytty','Hylätty','Hyväksy','Hylkää'],
  'fr-FR': ['Opération directe de l’administrateur','Demander un mouvement de caisse','Demander un apport','Demander un retrait','Demandes de caisse','Aucune demande pour cette session.','En attente','Approuvée','Refusée','Approuver','Refuser'],
  'de-DE': ['Direkte Buchung durch Administrator','Kassenbewegung beantragen','Einlage beantragen','Entnahme beantragen','Kassenanträge','Keine Anträge in dieser Sitzung.','Ausstehend','Genehmigt','Abgelehnt','Genehmigen','Ablehnen'],
  'el-GR': ['Άμεση ενέργεια διαχειριστή','Αίτημα κίνησης ταμείου','Αίτημα εισροής','Αίτημα ανάληψης','Αιτήματα ταμείου','Δεν υπάρχουν αιτήματα σε αυτή τη συνεδρία.','Σε εκκρεμότητα','Εγκρίθηκε','Απορρίφθηκε','Έγκριση','Απόρριψη'],
  'hu-HU': ['Közvetlen adminisztrátori művelet','Pénztári mozgás kérelmezése','Befizetés kérelmezése','Kivét kérelmezése','Pénztári kérelmek','Ebben a munkamenetben nincs kérelem.','Függőben','Jóváhagyva','Elutasítva','Jóváhagyás','Elutasítás'],
  'ga-IE': ['Gníomh díreach riarthóra','Iarr gluaiseacht airgid','Iarr breisiú airgid','Iarr aistarraingt','Iarratais airgid','Níl aon iarratas sa seisiún seo.','Ar feitheamh','Ceadaithe','Diúltaithe','Ceadaigh','Diúltaigh'],
  'it-IT': ['Operazione diretta dell’amministratore','Richiedi movimento di cassa','Richiedi versamento','Richiedi prelievo','Richieste di cassa','Nessuna richiesta in questa sessione.','In attesa','Approvata','Rifiutata','Approva','Rifiuta'],
  'lv-LV': ['Tieša administratora darbība','Pieprasīt kases kustību','Pieprasīt iemaksu','Pieprasīt izmaksu','Kases pieprasījumi','Šajā sesijā nav pieprasījumu.','Gaida apstiprinājumu','Apstiprināts','Noraidīts','Apstiprināt','Noraidīt'],
  'lt-LT': ['Tiesioginis administratoriaus veiksmas','Prašyti kasos operacijos','Prašyti įnešimo','Prašyti išėmimo','Kasos prašymai','Šiame seanse prašymų nėra.','Laukiama','Patvirtinta','Atmesta','Patvirtinti','Atmesti'],
  'mt-MT': ['Azzjoni diretta tal-amministratur','Itlob moviment ta’ flus','Itlob żieda ta’ flus','Itlob ġbid ta’ flus','Talbiet tal-flus','Ma hemmx talbiet f’din is-sessjoni.','Pendenti','Approvata','Miċħuda','Approva','Irrifjuta'],
  'pl-PL': ['Bezpośrednia operacja administratora','Złóż wniosek o operację kasową','Wniosek o wpłatę','Wniosek o wypłatę','Wnioski kasowe','Brak wniosków w tej sesji.','Oczekuje','Zatwierdzono','Odrzucono','Zatwierdź','Odrzuć'],
  'pt-PT': ['Operação directa do administrador','Pedir movimento de caixa','Pedir reforço de caixa','Pedir levantamento','Pedidos de caixa','Não há pedidos nesta sessão.','Pendente','Aprovado','Rejeitado','Aprovar','Rejeitar'],
  'ro-RO': ['Operațiune directă a administratorului','Solicitați o mișcare de numerar','Solicitați alimentare','Solicitați retragere','Solicitări de casă','Nu există solicitări în această sesiune.','În așteptare','Aprobată','Respinsă','Aprobă','Respinge'],
  'sk-SK': ['Priama operácia správcu','Požiadať o pohyb hotovosti','Požiadať o vklad','Požiadať o výber','Pokladničné žiadosti','V tejto relácii nie sú žiadosti.','Čaká sa','Schválené','Zamietnuté','Schváliť','Zamietnuť'],
  'sl-SI': ['Neposredno dejanje skrbnika','Zahtevaj blagajniški premik','Zahtevaj polog','Zahtevaj dvig','Blagajniške zahteve','V tej seji ni zahtev.','Na čakanju','Odobreno','Zavrnjeno','Odobri','Zavrni'],
  'es-ES': ['Operación directa del administrador','Solicitar movimiento de caja','Solicitar entrada de efectivo','Solicitar retirada','Solicitudes de caja','No hay solicitudes en esta sesión.','Pendiente','Aprobada','Rechazada','Aprobar','Rechazar'],
  'sv-SE': ['Direkt åtgärd av administratör','Begär kassahändelse','Begär insättning','Begär uttag','Kassabegäranden','Inga begäranden i det här passet.','Väntar','Godkänd','Avvisad','Godkänn','Avvisa'],
};

export function getCashApprovalMessage(locale: string, key: Key): string { return (rows[locale] ?? rows['en-GB'])[keys.indexOf(key)]; }
export function hasCashApprovalLocale(locale: string): boolean { return rows[locale]?.length === keys.length && rows[locale].every(value => value.length > 0); }
