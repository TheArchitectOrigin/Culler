//go:build !test_fake_routing

package main

import (
	"os"
	"path/filepath"
	"testing"

	"mc/verbs"
)

// Docker file sharing can keep the owner write bit on the host for an object
// that the container sealed to mode 0444. The canary gates setup, so an exact
// host mode for that object refused the whole installation.
func TestInspectHostAttachmentCanarySealedModes(t *testing.T) {
	payload := []byte("attachment canary object\n")
	object := func(t *testing.T, body []byte, mode os.FileMode) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "object")
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for _, tc := range []struct {
		name   string
		mode   os.FileMode
		sealed func(uint32) bool
		accept bool
	}{
		{"host seal", 0o444, hostSealedAttachmentCanaryMode, true},
		{"host seal with owner write", 0o644, hostSealedAttachmentCanaryMode, false},
		{"container seal", 0o444, containerSealedAttachmentCanaryMode, true},
		{"container seal with owner write", 0o644, containerSealedAttachmentCanaryMode, true},
		{"container seal with group write", 0o464, containerSealedAttachmentCanaryMode, false},
		{"container seal with other write", 0o446, containerSealedAttachmentCanaryMode, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := inspectHostAttachmentCanary(object(t, payload, tc.mode), payload, tc.sealed)
			if (err == nil) != tc.accept {
				t.Fatalf("mode %04o: accepted = %v, want %v (%v)", tc.mode, err == nil, tc.accept, err)
			}
		})
	}
	t.Run("the container seal keeps the size and byte checks", func(t *testing.T) {
		changed := append([]byte(nil), payload...)
		changed[0] ^= 1
		for name, body := range map[string][]byte{
			"wrong size":  payload[1:],
			"wrong bytes": changed,
		} {
			path := object(t, body, 0o644)
			if _, err := inspectHostAttachmentCanary(
				path, payload, containerSealedAttachmentCanaryMode,
			); err == nil {
				t.Fatalf("%s was accepted", name)
			}
		}
	})
}

func TestValidateAttachmentCanaryGateReportRefusesWidening(t *testing.T) {
	green := attachmentCanaryGateReport{
		IsDirectory: true,
		UID:         10001,
		GID:         10001,
		Mode:        0o700,
		Traverse:    "EACCES",
	}
	if err := validateAttachmentCanaryGateReport(green); err != nil {
		t.Fatalf("green private gate = %v", err)
	}
	for name, mutate := range map[string]func(*attachmentCanaryGateReport){
		"wrong kind": func(r *attachmentCanaryGateReport) { r.IsDirectory = false },
		"wrong uid":  func(r *attachmentCanaryGateReport) { r.UID = 0 },
		"wrong gid":  func(r *attachmentCanaryGateReport) { r.GID = 0 },
		"widened":    func(r *attachmentCanaryGateReport) { r.Mode = 0o755 },
		"traversable": func(r *attachmentCanaryGateReport) {
			r.Traverse = "OK"
		},
	} {
		t.Run(name, func(t *testing.T) {
			report := green
			mutate(&report)
			if err := validateAttachmentCanaryGateReport(report); err == nil {
				t.Fatalf("private gate report %#v was accepted", report)
			}
		})
	}
}

// Docker Desktop reports the SAME bind two ways — the host path, or that path
// under /host_mnt, the VM's mount point for shared host storage — and which one
// comes back is not stable. A raw comparison therefore refuses a correct canary
// and, because the canary gates supervision activation, refuses the whole
// deployment. The identical defect killed the Collie tier outright
// (resident/src/collie-envelope.ts). Nothing above this check had a test,
// because inspectAttachmentCanary reaches Docker on its first line.
func TestAttachmentCanaryAcceptsDockerDesktopHostMntSources(t *testing.T) {
	tree := verbs.AttachmentTreeReceipt{
		Session:          "h-abc",
		InboundPublished: "/Users/op/.culler/attachments/h-abc/in/published",
		Outbound:         "/Users/op/.culler/attachments/h-abc/out",
	}
	frameDir := "/Users/op/.culler/runs/attachment-canary/gen"
	plain := []attachmentCanaryMount{
		{Type: "bind", Source: tree.InboundPublished, Destination: "/mc/attachments/in"},
		{Type: "bind", Source: tree.Outbound, Destination: "/mc/private/attachments/out", RW: true},
		{Type: "bind", Source: frameDir, Destination: "/mc/attachment-canary"},
	}
	if err := checkAttachmentCanaryMounts(plain, tree, frameDir); err != nil {
		t.Fatalf("plain host paths must pass: %v", err)
	}

	prefixed := make([]attachmentCanaryMount, len(plain))
	for i, mount := range plain {
		mount.Source = "/host_mnt" + mount.Source
		prefixed[i] = mount
	}
	if err := checkAttachmentCanaryMounts(prefixed, tree, frameDir); err != nil {
		t.Fatalf("/host_mnt spelling of the same directories must pass: %v", err)
	}

	// Docker reported it per mount, not all-or-nothing: one wake refused at one
	// destination and the next at another, so the mixed shape is the real one.
	mixed := append([]attachmentCanaryMount(nil), plain...)
	mixed[1].Source = "/host_mnt" + mixed[1].Source
	if err := checkAttachmentCanaryMounts(mixed, tree, frameDir); err != nil {
		t.Fatalf("a per-mount mixture must pass: %v", err)
	}
}

func TestAttachmentCanaryHostMntCollapseWidensNothingPastThePrefix(t *testing.T) {
	tree := verbs.AttachmentTreeReceipt{
		Session:          "h-abc",
		InboundPublished: "/Users/op/in",
		Outbound:         "/Users/op/out",
	}
	frameDir := "/Users/op/frame"
	base := []attachmentCanaryMount{
		{Type: "bind", Source: tree.InboundPublished, Destination: "/mc/attachments/in"},
		{Type: "bind", Source: tree.Outbound, Destination: "/mc/private/attachments/out", RW: true},
		{Type: "bind", Source: frameDir, Destination: "/mc/attachment-canary"},
	}
	for _, substituted := range []string{
		"/host_mnt/Users/op/substituted", // prefixed, but a different directory
		"/host_mntUsers/op/in",           // lookalike: no separator, so nothing is stripped
		"/Users/op/substituted",
	} {
		drifted := append([]attachmentCanaryMount(nil), base...)
		drifted[0].Source = substituted
		if err := checkAttachmentCanaryMounts(drifted, tree, frameDir); err == nil {
			t.Fatalf("source %q must still be refused", substituted)
		}
	}
	// The access bit is untouched by the collapse.
	widened := append([]attachmentCanaryMount(nil), base...)
	widened[0].RW = true
	if err := checkAttachmentCanaryMounts(widened, tree, frameDir); err == nil {
		t.Fatal("a read-write inbound mount must still be refused")
	}
}
