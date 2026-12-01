package containerchoice

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/monosmith-app/monosmith/apps/smith/features/plugintrust"
	"github.com/monosmith-app/monosmith/apps/smith/shared/choiceprompt"
	"github.com/monosmith-app/monosmith/libs/words/words"
	"github.com/monosmith-app/monosmith/packages/plugin-sdk/containerengine"
)

// other is the answer that lets the person type a program.
const other = "other" // words:literal

// Command is `smith tools engine [program]`: show the container engine and
// choose the one this machine uses.
//
// Returns: the command.
func Command() *cobra.Command {
	return &cobra.Command{
		Use:   "engine [docker|podman|nerdctl|auto|<program>]",
		Short: words.Say("containerchoice.short"),
		Long:  words.Say("containerchoice.long"),
		Example: `  smith tools engine            # show it, and choose in a terminal
  smith tools engine podman
  smith tools engine auto       # find it again: docker, then podman, then nerdctl`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			home := plugintrust.Home()
			saved, err := Load(home)
			if err != nil {
				return err
			}
			if len(args) == 1 {
				return choose(out, home, args[0])
			}
			fmt.Fprintln(out, containerengine.Current().String())
			if !term.IsTerminal(int(os.Stdin.Fd())) {
				fmt.Fprintln(out, words.Say("containerchoice.how"))
				return nil
			}
			picked := ask(bufio.NewReader(os.Stdin), out, saved.ContainerEngine)
			return choose(out, home, picked)
		},
	}
}

// ask offers auto, the known engines (each says whether it is on PATH) and a
// typed program, and returns the answer.
func ask(in *bufio.Reader, out io.Writer, saved string) string {
	options := []choiceprompt.Option{{Label: words.Say("containerchoice.auto"), Value: containerengine.Auto, Hint: words.Say("containerchoice.auto.hint")}}
	for _, k := range containerengine.Known {
		hint := words.Say("containerchoice.missing")
		if p := FoundOnPath(k); p != "" {
			hint = words.Say("containerchoice.found", "path", p)
		}
		options = append(options, choiceprompt.Option{Label: k, Value: k, Hint: hint})
	}
	options = append(options, choiceprompt.Option{Label: words.Say("containerchoice.other"), Value: other, Hint: words.Say("containerchoice.other.hint")})
	def := containerengine.Auto
	if saved != "" {
		def = saved
		known := false
		for _, o := range options {
			known = known || o.Value == saved
		}
		if !known {
			def = other
		}
	}
	picked := choiceprompt.Ask(words.Say("containerchoice.question"), options, def, in, out)
	if picked != other {
		return picked
	}
	fmt.Fprint(out, words.Say("containerchoice.type"))
	line, _ := in.ReadString('\n')
	if typed := strings.TrimSpace(line); typed != "" {
		return typed
	}
	return saved
}

// choose saves the engine for this machine (Use) and says so; auto (or
// nothing) forgets it, so smith finds one again.
func choose(out io.Writer, home string, engine string) error {
	if err := Use(home, engine); err != nil {
		return err
	}
	saved, _ := Load(home)
	if saved.ContainerEngine == "" {
		fmt.Fprintln(out, words.Say("containerchoice.saved.auto", "file", Path(home)))
		fmt.Fprintln(out, containerengine.Current().String())
		return nil
	}
	fmt.Fprintln(out, words.Say("containerchoice.saved", "engine", saved.ContainerEngine, "file", Path(home)))
	if FoundOnPath(saved.ContainerEngine) == "" {
		fmt.Fprintln(out, words.Say("containerchoice.not_on_path", "engine", saved.ContainerEngine))
	}
	return nil
}
