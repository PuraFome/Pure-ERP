package auth

import "testing"

func TestSMTPConfigFromEnv(t *testing.T) {
	t.Setenv("SMTP_HOST", "")
	t.Setenv("SMTP_PORT", "")
	t.Setenv("SMTP_FROM", "")
	t.Setenv("SMTP_USERNAME", "")
	t.Setenv("SMTP_PASSWORD", "")
	if config, err := SMTPConfigFromEnv("http://localhost:4200"); err != nil || config != nil {
		t.Fatalf("empty SMTP configuration = (%#v, %v), want (nil, nil)", config, err)
	}

	t.Setenv("SMTP_HOST", "mail.example.test")
	if _, err := SMTPConfigFromEnv("http://localhost:4200"); err == nil {
		t.Fatal("partial SMTP configuration was accepted")
	}

	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_FROM", "Pure ERP <no-reply@example.test>")
	t.Setenv("SMTP_USERNAME", "mailer")
	t.Setenv("SMTP_PASSWORD", "secret")
	config, err := SMTPConfigFromEnv("https://erp.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if config.Host != "mail.example.test" || config.Port != 587 || config.From.Address != "no-reply@example.test" || config.Origin.String() != "https://erp.example.test" {
		t.Fatalf("unexpected SMTP config: %#v", config)
	}

	t.Setenv("SMTP_PORT", "0")
	if _, err := SMTPConfigFromEnv("https://erp.example.test"); err == nil {
		t.Fatal("invalid SMTP port was accepted")
	}
}

func TestNormalizeAccountEmail(t *testing.T) {
	got, err := normalizeAccountEmail("  Person@Example.Test ")
	if err != nil || got != "person@example.test" {
		t.Fatalf("normalizeAccountEmail() = (%q, %v)", got, err)
	}
	for _, input := range []string{"", "Person <person@example.test>", "not-an-email", "person@example.test\r\nBcc:attacker@example.test"} {
		if _, err := normalizeAccountEmail(input); err == nil {
			t.Errorf("normalizeAccountEmail(%q) accepted invalid input", input)
		}
	}
}
