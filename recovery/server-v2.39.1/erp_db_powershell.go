package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

//go:embed erp-certificates.ps1
var erpCertificateScript string

//go:embed erp-db-probe.ps1
var erpDBScript string

// Keep the Windows process command line bounded. The complete UTF-8 script is
// delivered through stdin, so query growth cannot exceed CreateProcess's limit.
const erpDBBootstrap = `[Console]::InputEncoding=New-Object Text.UTF8Encoding($false);$source=[Console]::In.ReadToEnd();& ([ScriptBlock]::Create($source))`

func erpDBPowerShellCommand(ctx context.Context, folder string) *exec.Cmd {
	prefix := "$SyncOnly=$false\n$PurchasePreview=$false\n"
	if dates, ok := erpDBPreviewOptions(ctx); ok {
		prefix = "$PurchasePreview=$true\n$DateFrom='" + strings.ReplaceAll(dates.From, "-", "") + "'\n$DateTo='" + strings.ReplaceAll(dates.To, "-", "") + "'\n"
	}
	if directory, _ := ctx.Value(pendingVendorsKey{}).(bool); directory {
		prefix += "$PendingVendors=$true\n"
	} else if dates, ok := ctx.Value(pendingPeriodKey{}).(erpDBPreviewRange); ok {
		if exclude, _ := ctx.Value(pendingExcludeDeliveredKey{}).(bool); exclude {
			prefix += "$ExcludeDelivered=$true\n"
		}
		prefix += "$PendingPurchases=$true\n$DateFrom='" + dates.From + "'\n$DateTo='" + dates.To + "'\n"
	}
	if syncOnly, _ := ctx.Value(erpDBSyncKey{}).(bool); syncOnly {
		prefix += "$SyncOnly=$true\n"
	}
	if order, ok := ctx.Value(erpOrderOutstandingKey{}).(string); ok {
		prefix += "$OutstandingOrder='" + strings.ReplaceAll(order, "'", "''") + "'\n"
	}
	if orders, ok := ctx.Value(erpOrderOutstandingBatchKey{}).([]string); ok {
		values := make([]string, len(orders))
		for i, order := range orders {
			values[i] = "'" + strings.ReplaceAll(order, "'", "''") + "'"
		}
		prefix += "$OutstandingOrders=@(" + strings.Join(values, ",") + ")\n"
	}
	if order, ok := ctx.Value(erpCertificateKey{}).(string); ok {
		prefix += "$CertificateOrder='" + strings.ReplaceAll(order, "'", "''") + "'\n"
	}
	if order, ok := ctx.Value(robotOrderKey{}).(string); ok {
		prefix += "$RobotOrder='" + strings.ReplaceAll(order, "'", "''") + "'\n"
	}
	if orders, ok := ctx.Value(robotBatchKey{}).([]string); ok && len(orders) > 1 {
		values := make([]string, len(orders))
		for i, order := range orders {
			values[i] = "'" + strings.ReplaceAll(order, "'", "''") + "'"
		}
		prefix += "$RobotBatch=@(" + strings.Join(values, ",") + ")\n"
	}
	script := prefix + "$ERPFolder='" + strings.ReplaceAll(folder, "'", "''") + "'\n" + strings.Replace(erpDBScript, "# CERTIFICATE_SCRIPT", erpCertificateScript, 1)
	units := utf16.Encode([]rune(erpDBBootstrap))
	encoded := make([]byte, len(units)*2)
	for i, unit := range units {
		binary.LittleEndian.PutUint16(encoded[i*2:], unit)
	}
	command := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded))
	command.Stdin = strings.NewReader(script)
	return command
}
