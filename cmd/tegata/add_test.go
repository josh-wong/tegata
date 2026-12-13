package main

import (
	"testing"

	"github.com/josh-wong/tegata/internal/i18n"
)

func TestAddCmd_UsesPassphrasePrompt(t *testing.T) {
	i18n.Init(i18n.LangEnUS)

	vaultPath, _ := createIntegrationVault(t)
	t.Setenv("TEGATA_VAULT", vaultPath)

	var gotPrompt string
	cmd := newAddCmdWithPassphraseReader(func(prompt string) ([]byte, error) {
		gotPrompt = prompt
		return []byte("wrong-passphrase"), nil
	})
	cmd.SetArgs([]string{"GitHub"})

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected unlock to fail with the test passphrase")
	}

	if wantPrompt := i18n.T("cmd.prompt.passphrase"); gotPrompt != wantPrompt {
		t.Errorf("passphrase prompt = %q, want %q", gotPrompt, wantPrompt)
	}
}
