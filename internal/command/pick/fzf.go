package pick

import (
	"os"
	"os/exec"
	"strings"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/cli"
)

func fzfAvailable() bool {
	_, err := exec.LookPath("fzf")
	return err == nil
}

// pickWithFzf pipes candidate lines into fzf (showing labels, hiding the id
// column) and prints the id of the chosen line.
func pickWithFzf(d *cli.Deps, cs []Choice) error {
	cmd := exec.Command("fzf", "--delimiter", "\t", "--with-nth", "2..")
	cmd.Stdin = strings.NewReader(lines(cs))
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return apperr.New(apperr.CategoryUser, "CANCELLED", "no selection made").
			WithHint("pick again, or pipe the command to get the id list instead")
	}
	id, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\t")
	return d.Out.Scalar(id)
}
