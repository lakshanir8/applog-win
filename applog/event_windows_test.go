//go:build windows

package applog

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Writes through the real Windows Event Log and reads the entries back with Get-WinEvent.
func TestEventLogRoundTripOnWindows(t *testing.T) {
	src := fmt.Sprintf("CadenceWinTest%d", time.Now().UnixNano())
	s := &EventLogSink{Source: src}
	recs := []Record{
		NewRecord(CatWriter, OpWriteLog, OK(), 12),
		NewRecord(CatStore, OpDayLoad, Failed(CodeBusy), 3),
		NewRecord(CatPresence, OpPresenceDeliver, Retry(CodeBusy, 1), 0),
		NewRecord(CatPresence, OpPresenceSample, OK(), 1), // debug: must not appear
		NewRecord(CatHousekeeping, OpJobAgent, GaveUp(CodeAgentNotReady, 3), 40),
	}
	if err := report(src+"Probe", EventInformation, 1, 100, "probe"); err != nil {
		t.Fatalf("write: %v", err)
	}
	for _, r := range recs {
		s.Log(r)
	}
	dump, _ := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
		"Start-Sleep 3; Get-WinEvent -LogName Application -FilterXPath \"*[EventData[Data='probe']]\" -ErrorAction SilentlyContinue | Select-Object Id,ProviderName,LevelDisplayName,TimeCreated | Format-List | Out-String; 'any-log:'; Get-WinEvent -ListLog * -ErrorAction SilentlyContinue | Where-Object { $_.RecordCount -and $_.LogName -match 'Cadence|Application' } | Select-Object LogName,RecordCount | Format-Table | Out-String; reg query HKLM\\SYSTEM\\CurrentControlSet\\Services\\EventLog\\Application /s | Select-String -Pattern 'CadenceWinTest' | Out-String").CombinedOutput()
	t.Logf("latest Application events:\n%s", dump)
	script := fmt.Sprintf(`$e = Get-WinEvent -FilterHashtable @{LogName='Application'; ProviderName='%s'} -ErrorAction SilentlyContinue |
  Sort-Object RecordId | ForEach-Object { [pscustomobject]@{ id=$_.Id; level=$_.LevelDisplayName; text=[string]$_.Properties[0].Value } }
if ($e) { ConvertTo-Json -InputObject @($e) -Compress } else { '[]' }`, src)
	type ev struct {
		ID    int    `json:"id"`
		Level string `json:"level"`
		Text  string `json:"text"`
	}
	var got []ev
	for i := 0; i < 30; i++ {
		out, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).Output()
		if err != nil {
			t.Fatalf("powershell: %v", err)
		}
		got = nil
		if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &got); err != nil {
			t.Fatalf("json: %v: %q", err, out)
		}
		if len(got) >= 4 {
			break
		}
		time.Sleep(time.Second)
	}
	want := []ev{
		{101, "Information", "writer write.log ok 12ms"},
		{100, "Error", "store day.load failed code=busy 3ms"},
		{102, "Warning", "presence presence.deliver retry code=busy attempt=1 0ms"},
		{103, "Error", "housekeeping job.agent gave up code=agent_not_ready attempt=3 40ms"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d events, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d: got %+v want %+v", i, got[i], want[i])
		}
	}
}
