package cli

import (
	"fmt"
	"regexp"
)

// secretPatterns match text that looks like a credential or an identifier
// (ADR 0009: descriptions of files never copy identifiers). docket keeps a
// permanent history, so a secret written once stays in every backup.
var secretPatterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{"private key", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"AWS access key", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"GitHub token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{30,}\b`)},
	{"Slack token", regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`)},
	{"API key", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{"Social Security number", regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)},
	{"password", regexp.MustCompile(`(?i)\b(password|passwd|passcode|pin)\s*[:=]\s*\S+`)},
}

// checkSecrets refuses text that looks like it holds a credential, unless
// force is set.
func checkSecrets(force bool, texts ...string) error {
	if force {
		return nil
	}
	for _, t := range texts {
		for _, p := range secretPatterns {
			if p.re.MatchString(t) {
				return fmt.Errorf("this looks like it contains a %s. docket keeps every version forever, "+
					"including in backups; store where the secret lives instead (\"in 1Password: Home Wi-Fi\"). "+
					"Pass --force if it is not a secret", p.name)
			}
		}
	}
	return nil
}
