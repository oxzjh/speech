package speech

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func Speak(ctx context.Context, text string) error {
	ps := fmt.Sprintf(`Add-Type -AssemblyName System.Speech;
$speak = New-Object System.Speech.Synthesis.SpeechSynthesizer;
$speak.Speak("%s");`, strings.ReplaceAll(text, "\"", "'"))
	return exec.CommandContext(ctx, "powershell", "-Command", ps).Run()
}
