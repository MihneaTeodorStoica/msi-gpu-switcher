package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestSetUefiGpuModeUpdatesByte(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "MsiDCVarData-test")
	originalPath := uefiVarPath
	uefiVarPath = path
	t.Cleanup(func() { uefiVarPath = originalPath })

	attrs := uint32(0x07)
	data := []byte{0x01, 0x01, 0x00, 0x00}
	payload := make([]byte, uefiDataBase+len(data))
	binary.LittleEndian.PutUint32(payload[:uefiDataBase], attrs)
	copy(payload[uefiDataBase:], data)
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatalf("write test var: %v", err)
	}

	if err := setUefiGpuMode(false); err != nil {
		t.Fatalf("setUefiGpuMode: %v", err)
	}

	_, updated, err := readUefiVar()
	if err != nil {
		t.Fatalf("readUefiVar: %v", err)
	}
	if len(updated) <= uefiModeByte {
		t.Fatalf("updated data too small: %d", len(updated))
	}
	if got := updated[uefiModeByte]; got != 0 {
		t.Fatalf("expected mode byte 0, got 0x%02x", got)
	}
}

func TestReadUefiVarTooSmall(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "MsiDCVarData-small")
	originalPath := uefiVarPath
	uefiVarPath = path
	t.Cleanup(func() { uefiVarPath = originalPath })

	if err := os.WriteFile(path, []byte{0x01, 0x02, 0x03}, 0o644); err != nil {
		t.Fatalf("write test var: %v", err)
	}

	if _, _, err := readUefiVar(); err == nil {
		t.Fatalf("expected error on short uefi var")
	}
}

func TestWriteUefiVarPreservesAttrsAndData(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "MsiDCVarData-write")
	originalPath := uefiVarPath
	uefiVarPath = path
	t.Cleanup(func() { uefiVarPath = originalPath })

	attrs := uint32(0x07)
	data := []byte{0x01, 0x02, 0x03, 0x04}
	if err := writeUefiVar(attrs, data); err != nil {
		t.Fatalf("writeUefiVar: %v", err)
	}

	readAttrs, readData, err := readUefiVar()
	if err != nil {
		t.Fatalf("readUefiVar: %v", err)
	}
	if readAttrs != attrs {
		t.Fatalf("attrs mismatch: got 0x%08x want 0x%08x", readAttrs, attrs)
	}
	if len(readData) != len(data) {
		t.Fatalf("data length mismatch: got %d want %d", len(readData), len(data))
	}
	for i := range data {
		if readData[i] != data[i] {
			t.Fatalf("data mismatch at %d: got 0x%02x want 0x%02x", i, readData[i], data[i])
		}
	}
}

func TestReadUefiGpuMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "MsiDCVarData-mode")
	originalPath := uefiVarPath
	uefiVarPath = path
	t.Cleanup(func() { uefiVarPath = originalPath })

	attrs := uint32(0x07)
	data := []byte{0x00, 0x01, 0x00}
	payload := make([]byte, uefiDataBase+len(data))
	binary.LittleEndian.PutUint32(payload[:uefiDataBase], attrs)
	copy(payload[uefiDataBase:], data)
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatalf("write test var: %v", err)
	}

	mode, err := readUefiGpuMode()
	if err != nil {
		t.Fatalf("readUefiGpuMode: %v", err)
	}
	if !mode {
		t.Fatalf("expected discrete mode true")
	}
}

func TestDetectSupportedBoardMS17Q2(t *testing.T) {
	dir := t.TempDir()
	originalPath := dmiPath
	dmiPath = dir
	t.Cleanup(func() { dmiPath = originalPath })

	writeDMIFile(t, dir, "sys_vendor", "Micro-Star International Co., Ltd.")
	writeDMIFile(t, dir, "board_vendor", "Micro-Star International Co., Ltd.")
	writeDMIFile(t, dir, "board_name", "MS-17Q2")
	writeDMIFile(t, dir, "product_name", "Titan GT77HX 13VI")

	board, id, ok := detectSupportedBoard()
	if !ok {
		t.Fatalf("expected supported board, got %+v", id)
	}
	if board.name != "MSI Titan GT77HX 13VI (MS-17Q2)" {
		t.Fatalf("board mismatch: got %q", board.name)
	}
	if id.boardName != "MS-17Q2" {
		t.Fatalf("board name mismatch: got %q", id.boardName)
	}
}

func TestRequireSupportedBoardRejectsUnknown(t *testing.T) {
	dir := t.TempDir()
	originalPath := dmiPath
	dmiPath = dir
	t.Cleanup(func() { dmiPath = originalPath })

	writeDMIFile(t, dir, "sys_vendor", "Other Vendor")
	writeDMIFile(t, dir, "board_vendor", "Other Vendor")
	writeDMIFile(t, dir, "board_name", "Other Board")
	writeDMIFile(t, dir, "product_name", "Other Product")

	if err := requireSupportedBoard(); err == nil {
		t.Fatalf("expected unsupported board error")
	}
}

func writeDMIFile(t *testing.T, dir, name, value string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value+"\n"), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}
