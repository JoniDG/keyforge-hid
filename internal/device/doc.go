// Package device handles HID device enumeration, identification (VID/PID),
// and lifecycle (open/close). It does not interpret input reports —
// see the events package for that.
//
// # Input catalog
//
// The inputs catalog served by hid.Source.DiscoverDevice is curated per
// device (the Controls field in known.go) and describes the provisioned
// keypad: key_0x68…key_0x71 and encoder_0 / encoder_1. Every input
// carries a layout ({x, y} in key units, w / h omitted = 1) in the
// canonical orientation (horizontal, encoders on the right, keys 1–5 on
// top: keys at y=0 / y=1, x=0..4; encoders at x=5.5) and no label: the
// GUI numbers inputs by position according to the device's rotation, so
// the catalog does not ship positional labels ("Key 1"). A test checks
// that every input has a layout, no label, and no overlapping rects.
//
// Ids are not derived from the code the keypad emits. KnownDevice.Codes
// translates them: Keys (keyboard usage to id), Encoders (Consumer usage
// to id plus action) and ConsumerKeys (Consumer usage to key id, for the
// Windows layout); the mappers receive it through events.StreamAll. A
// test ties the vendor layout, Codes and the catalog together.
//
// # Muted layout
//
// Decided 2026-10-28. The keypad's configuration lives on the PC (the
// Stream Deck model): with KeyForge every input does only what the user
// binds, and the OS does nothing. The layout uses usages the HID Usage
// Tables reserve: keys at keyboard 0xA5–0xAE (no modifiers), encoders at
// Consumer 0x0007–0x000C. Linux maps them to KEY_UNKNOWN (a kernel code)
// and macOS ignores them (checked on hardware); KeyForge still reads them
// from the raw reports.
//
// Keys go through the keyboard report (up to 6 at once) and not through
// Consumer, which carries a single usage and sends 00 00 when any input is
// released (two held keys cannot be told apart on release).
//
// The factory layout is not restored on close (the firmware has no
// volatile writes): on a PC without KeyForge a provisioned keypad does
// nothing, and that is intentional. With this layout seizing is no longer
// needed.
//
// Windows cannot read any keyboard collection: it opens them exclusively,
// and kbdhid drops usages outside the range the descriptor declares
// (0x00–0x65 on this keypad, verified on hardware), and inside that range
// every usage is a real key. So on Windows Provision writes
// Vendor.WindowsLayout through VendorInterface.PlatformLayout(): keys at
// reserved Consumer 0x000D–0x0016 (Codes.ConsumerKeys maps them to the
// same ids key_0x68…key_0x71), encoders unchanged. IdentifiedDevice.Inputs
// leaves out the keyboard role on Windows (platformReads) and everything
// is read from the Consumer collection with the ConsumerMapper. The cost:
// the Consumer report carries a single usage, so on Windows overlapping
// keys release early (hold K1 + press K2 → release K1, press K2; releasing
// K1 afterwards emits nothing); each key still emits exactly one press. An
// earlier attempt (F13–F22 read through Raw Input) received nothing,
// being outside the declared range, and was removed.
//
// Encoders with this layout are validated on Windows hardware; the keys
// are NOT yet: resume from the checklist in
// docs/hid-device-keyforge-keypad.md §5.3.
//
// # LED gamma
//
// KnownDevice.Vendor.Gamma is 3.5 for the reference keypad, measured by
// eye against a screen: 2.8 fell short, 4.5 overshot, and a plain gamma
// that did not preserve the peak channel darkened too much. It is
// hardware-specific. The measurement is in
// docs/hid-device-keyforge-keypad.md §4.3; the formula lives in
// vendor.RGB.Corrected.
//
// # Access denied
//
// ErrAccessDenied is returned when the OS denies the process an
// interface. On Windows, mouse and keyboard collections are opened
// exclusively (ERROR_ACCESS_DENIED). On macOS without Input Monitoring
// permission the open fails with 0xE00002E2 (kIOReturnNotPermitted),
// matched by text because go-hid only returns hidapi's message.
//
// # Windows reader
//
// On Windows the opener reads every input interface (in practice, the
// Consumer collection) with its own overlapped reader
// (overlapped_windows.go), not through hidapi: hidapi's hid_close on
// Windows frees the buffer and the OVERLAPPED while a read is still
// pending, and the kernel ends up writing to freed memory (heap
// corruption 0xc0000374 after thousands of open/close cycles). The own
// reader cancels with CancelIoEx and waits for the read before closing.
// The vendor interface still goes through hidapi and keeps the risk on
// its error paths (an expired ack ErrVendorNoAck, a cancelled ctx or a
// timed-out write close with an I/O still pending).
//
// # OpenPath
//
// OpenPath is the only way any package opens a hidapi device: nothing
// outside this package calls hid.OpenPath directly. OpenPath opens under
// the same lock as enumeration and with the mode set by SetSeize; a bare
// hid.OpenPath can run hidapi's implicit hid_init, which on macOS resets
// the mode to seize. The vendor interface (FF00) is not a keyboard: on
// macOS it opens without sudo in both seize and shared mode, so Provision
// inherits the process mode without trouble.
package device
