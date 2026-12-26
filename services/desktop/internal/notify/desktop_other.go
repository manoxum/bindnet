//go:build !linux

package notify

import (
	"log"
	"os"
	"os/exec"
	"runtime"

	"bindnet/desktop/internal/system"
)

// Os textos vêm de fora: passam pelo ambiente e nunca fazem parte do código executado.
const (
	macScript = `ObjC.import("stdlib"); const app = Application.currentApplication(); app.includeStandardAdditions = true;
app.displayNotification($.getenv("BINDNET_BODY"), {withTitle: "Bindnet", subtitle: $.getenv("BINDNET_TITLE")});`
	windowsScript = `$ErrorActionPreference='Stop'
[void][Windows.UI.Notifications.ToastNotificationManager,Windows.UI.Notifications,ContentType=WindowsRuntime]
$x=[Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02)
$t=$x.GetElementsByTagName('text'); [void]$t.Item(0).AppendChild($x.CreateTextNode($env:BINDNET_TITLE)); [void]$t.Item(1).AppendChild($x.CreateTextNode($env:BINDNET_BODY))
$id='{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe'
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($id).Show([Windows.UI.Notifications.ToastNotification]::new($x))`
)

// Desktop mostra avisos simples; a decisão toma-se no painel.
func Desktop(func(page string)) (show func(string, Notice), clear func(string)) {
	return func(_ string, notice Notice) {
		command := exec.Command("osascript", "-l", "JavaScript", "-e", macScript)
		if runtime.GOOS == "windows" {
			command = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", windowsScript)
		}
		command.Env = append(os.Environ(), "BINDNET_TITLE="+notice.Title, "BINDNET_BODY="+notice.Body)
		system.Quiet(command)
		go func() {
			if err := command.Run(); err != nil {
				log.Printf("aviso não mostrado: %v", err)
			}
		}()
	}, func(string) {}
}
