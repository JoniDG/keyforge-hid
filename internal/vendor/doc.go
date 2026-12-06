// Package vendor drives the reference keypad's vendor-specific HID
// interface (UsagePage 0xFF00): the command/response channel the
// manufacturer's configurator uses to remap inputs and set the RGB.
//
// The wire format is documented in docs/hid-device-keyforge-keypad.md
// §4.3.
//
// # Commands
//
// Every packet is built here from the 4 verified commands: read slot,
// write slot, effect and color. The destructive ones (factory reset
// 06 0F FF, bootloader entry 5A A0) are deliberately not implemented, and
// no raw-send escape hatch is exported. A test enforces it.
//
// Slot writes persist in the device: any mapping change must be
// revertible by writing the factory values back slot by slot.
//
// # Limits
//
// The client only accepts indices inside the verified ranges
// (KnownDevice.Vendor.Slots / LEDs) and only works on layer 0 (the other
// layers are untested). The firmware acks any index, so the driver sets
// the limit.
//
// An ack only counts if it also echoes the payload sent, so a late ack
// of an earlier command is not taken as confirmation.
//
// # Retries
//
// The keypad rejects a report that arrives while it processes another
// one (macOS: IOHIDDeviceSetReport fails at once with 0xE00002BC). Within
// one Client it does not happen (every command waits for its ack), but
// two processes using the interface at once collide (e.g. two keyforged,
// or probe with the daemon running). The client tries every write up to
// 4 times in total (3 resends, at 20/40/80 ms); that is safe because
// every command is idempotent.
//
// # Opening
//
// Open receives the open function; the wiring always passes
// device.OpenPath (see internal/device for why nothing outside it calls
// hid.OpenPath).
//
// # Color correction
//
// The LEDs respond linearly while a screen '#RRGGBB' is gamma-encoded, so
// uncorrected weak channels wash the color out toward white (#80ff80
// looked white). RGB.Corrected maps each channel to
// peak·(channel/peak)^gamma, where peak is the brightest channel: it
// keeps the strongest channel (the brightness picked), floors lit
// channels at 01, and leaves greys and primaries unchanged; gamma <= 0
// means no correction. The per-device exponent lives in
// device.KnownDevice.Vendor.Gamma.
package vendor
