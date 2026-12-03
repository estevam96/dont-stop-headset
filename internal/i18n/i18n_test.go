package i18n

import (
	"reflect"
	"testing"
)

func TestNormalizeAndResolveLanguage(t *testing.T) {
	if got := NormalizeLanguage("pt-BR"); got != LangPTBR {
		t.Fatalf("NormalizeLanguage(pt-BR) = %q, want %q", got, LangPTBR)
	}
	if got := NormalizeLanguage("PT"); got != LangPTBR {
		t.Fatalf("NormalizeLanguage(PT) = %q, want %q", got, LangPTBR)
	}
	if got := NormalizeLanguage("en-US"); got != LangEN {
		t.Fatalf("NormalizeLanguage(en-US) = %q, want %q", got, LangEN)
	}
	if got := NormalizeLanguage("invalid"); got != LangAuto {
		t.Fatalf("NormalizeLanguage(invalid) = %q, want %q", got, LangAuto)
	}

	if got := ResolveLanguage(LangPTBR); got != LangPTBR {
		t.Fatalf("ResolveLanguage(pt-BR) = %q, want %q", got, LangPTBR)
	}
	if got := ResolveLanguage(LangEN); got != LangEN {
		t.Fatalf("ResolveLanguage(en) = %q, want %q", got, LangEN)
	}
	if got := resolveFromLocale("pt_BR.UTF-8"); got != LangPTBR {
		t.Fatalf("resolveFromLocale(pt_BR.UTF-8) = %q, want %q", got, LangPTBR)
	}
	if got := resolveFromLocale("en_US.UTF-8"); got != LangEN {
		t.Fatalf("resolveFromLocale(en_US.UTF-8) = %q, want %q", got, LangEN)
	}
}

func TestCatalogCompleteness(t *testing.T) {
	for name, cat := range map[string]Catalog{
		"pt-BR": ptBRCatalog,
		"en":    enCatalog,
	} {
		v := reflect.ValueOf(cat)
		typ := v.Type()
		for i := 0; i < v.NumField(); i++ {
			if v.Field(i).String() == "" {
				t.Errorf("%s catalog field %s is empty", name, typ.Field(i).Name)
			}
		}
	}
}
