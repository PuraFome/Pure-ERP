package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/jackc/pgx/v5"
)

const maxTermsDocumentBytes = 256 * 1024

var (
	termsVersionPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	termsLocalePattern  = regexp.MustCompile(`^[a-z]{2}(?:-[A-Z]{2})?$`)
	termsHashPattern    = regexp.MustCompile(`^[a-f0-9]{64}$`)
	errTermsUnavailable = errors.New("terms documents are not configured")
	errTermsNotFound    = errors.New("terms document not found for locale")
	errTermsInvalid     = errors.New("invalid terms document configuration")
)

// TermsConfig points to immutable, counsel-approved documents supplied by the
// deployment. The application never creates or edits legal text.
type TermsConfig struct {
	Version   string
	Directory string
}

type termsDocument struct {
	version string
	locale  string
	content string
	hash    [sha256.Size]byte
}

func TermsConfigFromEnv() (TermsConfig, error) {
	rawVersion := os.Getenv("TERMS_VERSION")
	version := strings.TrimSpace(rawVersion)
	directory := strings.TrimSpace(os.Getenv("TERMS_DOCUMENT_DIR"))
	if rawVersion != version {
		return TermsConfig{}, errTermsInvalid
	}
	if version == "" && directory == "" {
		return TermsConfig{}, nil
	}
	if !termsVersionPattern.MatchString(version) || directory == "" {
		return TermsConfig{}, errTermsInvalid
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return TermsConfig{}, errTermsInvalid
	}
	info, err := os.Stat(absolute)
	if err != nil || !info.IsDir() {
		return TermsConfig{}, errTermsInvalid
	}
	return TermsConfig{Version: version, Directory: absolute}, nil
}

func (config TermsConfig) enabled() bool { return config.Version != "" && config.Directory != "" }

func (config TermsConfig) document(locale string) (termsDocument, error) {
	if !config.enabled() {
		return termsDocument{}, errTermsUnavailable
	}
	if !termsLocalePattern.MatchString(locale) {
		return termsDocument{}, errTermsNotFound
	}
	path := filepath.Join(config.Directory, config.Version, locale+".md")
	resolvedRoot, err := filepath.EvalSymlinks(config.Directory)
	if err != nil {
		return termsDocument{}, errTermsNotFound
	}
	resolvedDirectory, err := filepath.EvalSymlinks(filepath.Join(resolvedRoot, config.Version))
	if err != nil {
		return termsDocument{}, errTermsNotFound
	}
	versionRelative, err := filepath.Rel(resolvedRoot, resolvedDirectory)
	if err != nil || versionRelative == ".." || strings.HasPrefix(versionRelative, ".."+string(filepath.Separator)) {
		return termsDocument{}, errTermsNotFound
	}
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return termsDocument{}, errTermsNotFound
	}
	relative, err := filepath.Rel(resolvedDirectory, resolvedPath)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return termsDocument{}, errTermsNotFound
	}
	info, err := os.Stat(resolvedPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxTermsDocumentBytes {
		return termsDocument{}, errTermsNotFound
	}
	content, err := os.ReadFile(resolvedPath)
	if err != nil || !utf8.Valid(content) || strings.TrimSpace(string(content)) == "" {
		return termsDocument{}, errTermsNotFound
	}
	document := termsDocument{version: config.Version, locale: locale, content: string(content)}
	document.hash = sha256.Sum256(content)
	return document, nil
}

func (s *IdentityService) GetCurrentTermsDocument(ctx context.Context, req *connect.Request[stockv1.GetCurrentTermsDocumentRequest]) (*connect.Response[stockv1.GetCurrentTermsDocumentResponse], error) {
	principal, err := s.authenticateSession(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	locale, err := s.tenantDefaultLocale(ctx, principal)
	if err != nil {
		return nil, internalError()
	}
	if req.Msg.GetLocale() != locale {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("o idioma solicitado não corresponde ao idioma padrão da loja"))
	}
	document, err := s.terms.document(locale)
	if errors.Is(err, errTermsUnavailable) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("termos atuais não foram publicados"))
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("documento de termos indisponível para este idioma"))
	}
	accepted, err := s.hasAcceptedTerms(ctx, principal, document)
	if err != nil {
		return nil, internalError()
	}
	return connect.NewResponse(&stockv1.GetCurrentTermsDocumentResponse{
		Version: document.version, Locale: document.locale, Content: document.content,
		Sha256: hex.EncodeToString(document.hash[:]), Accepted: accepted,
	}), nil
}

func (s *IdentityService) AcceptTermsDocument(ctx context.Context, req *connect.Request[stockv1.AcceptTermsDocumentRequest]) (*connect.Response[stockv1.AcceptTermsDocumentResponse], error) {
	principal, err := s.authenticateSession(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	locale, err := s.tenantDefaultLocale(ctx, principal)
	if err != nil {
		return nil, internalError()
	}
	if req.Msg.GetLocale() != locale {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("o idioma solicitado não corresponde ao idioma padrão da loja"))
	}
	document, err := s.terms.document(locale)
	if err != nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("documento de termos indisponível"))
	}
	if req.Msg.GetVersion() != document.version || !termsHashPattern.MatchString(req.Msg.GetSha256()) || req.Msg.GetSha256() != hex.EncodeToString(document.hash[:]) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("o documento apresentado não corresponde à versão atual"))
	}
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO terms_acceptances (tenant_id,user_id,terms_version,locale,channel,document_sha256) VALUES ($1,$2,$3,$4,'web',$5) ON CONFLICT DO NOTHING`, string(principal.TenantID), principal.UserID, document.version, document.locale, document.hash[:])
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'user',$2,'terms',gen_random_uuid(),'terms.accept',gen_random_uuid()::STRING,jsonb_build_object('version',$3::STRING,'locale',$4::STRING,'sha256',$5::STRING))`, string(principal.TenantID), principal.UserID, document.version, document.locale, hex.EncodeToString(document.hash[:])); err != nil {
				return err
			}
		}
		var accepted bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM terms_acceptances WHERE tenant_id=$1 AND user_id=$2 AND terms_version=$3 AND locale=$4 AND document_sha256=$5)`, string(principal.TenantID), principal.UserID, document.version, document.locale, document.hash[:]).Scan(&accepted); err != nil {
			return err
		}
		if !accepted {
			return errors.New("terms acceptance insert was not visible")
		}
		return nil
	})
	if err != nil {
		return nil, internalError()
	}
	return connect.NewResponse(&stockv1.AcceptTermsDocumentResponse{
		Accepted: true, Version: document.version, Locale: document.locale,
		Sha256: hex.EncodeToString(document.hash[:]),
	}), nil
}

func (s *IdentityService) termsStatus(ctx context.Context, principal Principal, locale string) (active, accepted string, err error) {
	if !s.terms.enabled() {
		return "", "", nil
	}
	active = s.terms.Version
	document, err := s.terms.document(locale)
	if err != nil {
		if errors.Is(err, errTermsNotFound) {
			return active, "", nil
		}
		return "", "", err
	}
	acceptedTerms, err := s.hasAcceptedTerms(ctx, principal, document)
	if err != nil {
		return "", "", err
	}
	if acceptedTerms {
		accepted = document.version
	}
	return active, accepted, nil
}

func (s *IdentityService) requireTermsAcceptance(ctx context.Context, principal Principal) error {
	if !s.terms.enabled() {
		return nil
	}
	locale, err := s.tenantDefaultLocale(ctx, principal)
	if err != nil {
		return internalError()
	}
	document, err := s.terms.document(locale)
	if err != nil {
		return connect.NewError(connect.CodeFailedPrecondition, errors.New("aceite da versão atual dos termos obrigatório"))
	}
	var accepted bool
	if err := s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM terms_acceptances WHERE tenant_id=$1 AND user_id=$2 AND terms_version=$3 AND locale=$4 AND document_sha256=$5)`, string(principal.TenantID), principal.UserID, document.version, locale, document.hash[:]).Scan(&accepted)
	}); err != nil {
		return internalError()
	}
	if accepted {
		return nil
	}
	return connect.NewError(connect.CodeFailedPrecondition, errors.New("aceite da versão atual dos termos obrigatório"))
}

func (s *IdentityService) tenantDefaultLocale(ctx context.Context, principal Principal) (string, error) {
	var locale string
	err := s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT default_locale FROM company_settings WHERE tenant_id=$1`, string(principal.TenantID)).Scan(&locale)
	})
	return locale, err
}

func (s *IdentityService) hasAcceptedTerms(ctx context.Context, principal Principal, document termsDocument) (bool, error) {
	var accepted bool
	err := s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM terms_acceptances WHERE tenant_id=$1 AND user_id=$2 AND terms_version=$3 AND locale=$4 AND document_sha256=$5)`, string(principal.TenantID), principal.UserID, document.version, document.locale, document.hash[:]).Scan(&accepted)
	})
	return accepted, err
}
