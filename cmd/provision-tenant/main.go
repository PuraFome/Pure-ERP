package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/mail"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	isocurrency "github.com/gromey/currency"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	slugPattern     = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	countryPattern  = regexp.MustCompile(`^[A-Z]{2}$`)
	currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
	localePattern   = regexp.MustCompile(`^[a-z]{2}-[A-Z]{2}$`)
	marketCountries = map[string]bool{
		"AT": true, "BE": true, "BG": true, "BR": true, "CY": true, "CZ": true, "DE": true,
		"DK": true, "EE": true, "ES": true, "FI": true, "FR": true, "GR": true, "HR": true,
		"HU": true, "IE": true, "IT": true, "LT": true, "LU": true, "LV": true, "MT": true,
		"NL": true, "PL": true, "PT": true, "RO": true, "SE": true, "SI": true, "SK": true,
	}
	marketLocales = map[string]bool{
		"bg-BG": true, "hr-HR": true, "cs-CZ": true, "da-DK": true, "nl-NL": true,
		"en-GB": true, "et-EE": true, "fi-FI": true, "fr-FR": true, "de-DE": true,
		"el-GR": true, "hu-HU": true, "ga-IE": true, "it-IT": true, "lv-LV": true,
		"lt-LT": true, "mt-MT": true, "pl-PL": true, "pt-PT": true, "pt-BR": true,
		"ro-RO": true, "sk-SK": true, "sl-SI": true, "es-ES": true, "sv-SE": true,
	}
)

func main() {
	slug := flag.String("slug", "", "identificador público único da loja")
	adminName := flag.String("admin-name", "", "nome do primeiro administrador")
	adminEmail := flag.String("admin-email", "", "e-mail do primeiro administrador")
	companyName := flag.String("company-name", "", "nome da empresa")
	country := flag.String("country-code", "", "código ISO 3166-1 alpha-2")
	region := flag.String("region-code", "", "região administrativa da empresa")
	locale := flag.String("locale", "", "locale padrão, por exemplo pt-BR")
	currency := flag.String("currency-code", "", "moeda funcional ISO 4217")
	timezone := flag.String("timezone", "", "fuso IANA, por exemplo America/Sao_Paulo")
	fiscalRequiredText := flag.String("fiscal-document-required", "", "obrigatório: true ou false conforme a matriz fiscal aprovada")
	externalFiscalSystem := flag.String("external-fiscal-system", "", "emissor ou procedimento fiscal externo validado")
	flag.Parse()
	if *fiscalRequiredText == "" {
		log.Fatal("--fiscal-document-required deve ser informado explicitamente")
	}
	fiscalRequired, err := strconv.ParseBool(*fiscalRequiredText)
	if err != nil {
		log.Fatal("--fiscal-document-required aceita somente true ou false")
	}

	databaseURL := os.Getenv("MIGRATOR_DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("MIGRATOR_DATABASE_URL é obrigatório")
	}
	password := os.Getenv("INITIAL_ADMIN_PASSWORD")
	if err := validate(*slug, *adminName, *adminEmail, *companyName, *country, *region, *locale, *currency, *timezone, fiscalRequired, *externalFiscalSystem, password); err != nil {
		log.Fatal(err)
	}
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		log.Fatalf("não foi possível proteger a senha inicial: %v", err)
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		log.Fatalf("MIGRATOR_DATABASE_URL inválida: %v", err)
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatalf("não foi possível abrir conexão de provisionamento: %v", err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("não foi possível conectar ao CockroachDB: %v", err)
	}

	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		log.Fatalf("não foi possível iniciar o provisionamento: %v", err)
	}
	defer tx.Rollback(ctx)
	var tenantID, userID string
	if err := tx.QueryRow(ctx, `INSERT INTO tenants (id, slug, status) VALUES (gen_random_uuid(), $1, 'provisioning') RETURNING id::STRING`, *slug).Scan(&tenantID); err != nil {
		log.Fatalf("não foi possível criar tenant (slug já usado ou banco indisponível)")
	}
	if err := tx.QueryRow(ctx, `INSERT INTO users (id, name, email, password_hash) VALUES (gen_random_uuid(), $1, $2, $3) RETURNING id::STRING`, strings.TrimSpace(*adminName), strings.ToLower(strings.TrimSpace(*adminEmail)), passwordHash).Scan(&userID); err != nil {
		log.Fatal("não foi possível criar a identidade inicial (e-mail já usado ou banco indisponível)")
	}
	trustedTenant, err := tenant.ParseID(tenantID)
	if err != nil {
		log.Fatal("o banco retornou um identificador de tenant inválido")
	}
	if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+string(trustedTenant)+"'"); err != nil {
		log.Fatal("não foi possível vincular o contexto de tenant à transação")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id, user_id) VALUES ($1, $2)`, tenantID, userID); err != nil {
		log.Fatal("não foi possível registrar a membership inicial")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id, user_id, role_code) VALUES ($1, $2, 'admin')`, tenantID, userID); err != nil {
		log.Fatal("não foi possível registrar o perfil administrador")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_locations (tenant_id) VALUES ($1)`, tenantID); err != nil {
		log.Fatal("não foi possível criar o depósito principal")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth_user_tenant_index (user_id, tenant_id) VALUES ($1, $2)`, userID, tenantID); err != nil {
		log.Fatal("não foi possível registrar a loja para seleção no login")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id, company_name, country_code, region_code, default_locale, currency_code, timezone, fiscal_document_required, external_fiscal_system) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''))`, tenantID, strings.TrimSpace(*companyName), *country, strings.TrimSpace(*region), *locale, *currency, *timezone, fiscalRequired, strings.TrimSpace(*externalFiscalSystem)); err != nil {
		log.Fatal("não foi possível registrar as configurações da empresa")
	}
	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("não foi possível confirmar o provisionamento: %v", err)
	}
	log.Printf("tenant %s provisionado aguardando validação e ativação do mercado", *slug)
}

func validate(slug, adminName, adminEmail, companyName, country, region, locale, currency, timezone string, fiscalRequired bool, externalFiscalSystem, password string) error {
	if !slugPattern.MatchString(slug) {
		return fmt.Errorf("slug inválido: use letras minúsculas, números e hífens")
	}
	if strings.TrimSpace(adminName) == "" || strings.TrimSpace(companyName) == "" {
		return fmt.Errorf("admin-name e company-name são obrigatórios")
	}
	email := strings.ToLower(strings.TrimSpace(adminEmail))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 254 {
		return fmt.Errorf("admin-email inválido")
	}
	currencyValue, currencyErr := isocurrency.Identify(currency)
	if !countryPattern.MatchString(country) || !marketCountries[country] || strings.TrimSpace(region) == "" || !localePattern.MatchString(locale) || !marketLocales[locale] || !currencyPattern.MatchString(currency) || currencyErr != nil || currencyValue.MinorUnits().String() == isocurrency.NotApplicable {
		return fmt.Errorf("country-code, region-code, locale e currency-code são obrigatórios e devem usar códigos válidos")
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return fmt.Errorf("timezone precisa ser um identificador IANA válido")
	}
	if fiscalRequired && strings.TrimSpace(externalFiscalSystem) == "" {
		return fmt.Errorf("external-fiscal-system é obrigatório quando documento fiscal é exigido")
	}
	if err := auth.ValidatePassword(password); err != nil {
		return fmt.Errorf("INITIAL_ADMIN_PASSWORD: %w", err)
	}
	return nil
}
