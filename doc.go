// Package hid is the public entry point to keyforge-hid. It discovers the
// HID keypad the built-in registry recognizes and streams its decoded
// input reports as protocol.InputEvent values, wrapping the enumeration /
// identification / decoding pipeline that lives under internal/ so other
// modules (notably keyforge-core) can consume hardware events without
// reaching into internal packages. internal/ is not importable from other
// modules by design: this package is the only importable surface.
//
// # Construction
//
// New wires the real pipeline: the enumerator, the identifier with the
// default registry, and the opener. The enumerator / identifier / opener /
// setSeize / openVendor seams are unexported fields that tests inject, so
// the tests run without hidapi or cgo (CI has no hardware).
//
// # Discovery
//
// Source.Discover returns the first recognized device. Its Device.ID is
// the protocol.DeviceID the events will carry; core needs it to build
// bindings before streaming. It returns ErrNoRecognizedDevice when no
// recognized device is connected.
//
// Source.DiscoverDevice returns the same device as a full protocol.Device
// (id, vendor_id / product_id as 4-digit lowercase hex, path, optional
// manufacturer / product / serial_number, and inputs with the catalog of
// logical inputs), so the core daemon can persist it in devices.json and
// serve it through list_devices without opening or streaming it. It
// returns the same ErrNoRecognizedDevice when no keypad is connected. The
// catalog describes the provisioned keypad (see Provision); how it is
// curated and how input ids are assigned is documented in
// internal/device.
//
// # Provision
//
// Source.Provision writes the KeyForge layout (KnownDevice.Vendor.Layout)
// to the keypad through its vendor interface, so every key and encoder
// emits a distinct code that no OS acts on (see "Muted layout" in
// internal/device). The layout persists in the device and only the slots
// that differ are written, so Provision can run any number of times. It
// does not need sudo on macOS and can run while Stream is active. It
// returns ErrNoRecognizedDevice without a keypad and ErrNoVendorInterface
// when the device has no vendor interface.
//
// ctx bounds the whole call (resolve plus vendor exchange): when it is
// cancelled or expires, Provision stops, closes the interface and returns
// ctx.Err() wrapped. Cancellation is cooperative (checked before every
// write and on every ack poll, ~50 ms); an OpenPath or Write stuck inside
// hidapi cannot be interrupted.
//
// Unprovisioned, the keypad emits the factory chord (mod_lctrl +
// key_0x04) and both encoders collapse into encoder_0; none of these are
// in the catalog.
//
// # PaintInputs
//
// Source.PaintInputs paints exactly the inputs in the map (input id to
// '#RRGGBB' in any case, '#000000' = off) and leaves the keypad in the
// user light effect (05), without which per-key colors are not shown:
// colors first (in LED order), then the effect. Everything is validated
// before opening: an input outside the catalog or without a LED fails
// with ErrInputNotRGB, a malformed color with ErrInvalidColor. Without a
// keypad or vendor interface it returns the same sentinels as Provision.
//
// The RGB inputs are the ones the catalog flags rgb (the 10 keys); the
// input-to-LED mapping lives in KnownDevice.Vendor.LEDs (index = LED) and
// a test ties it to the Controls flags. Opening path, ctx handling and
// "works while Stream runs" are the same as Provision. A failure midway
// can leave some keys painted; calling again converges. Inputs missing
// from the map keep the color stored in the device (it persists across
// re-plugs): to repaint a profile, core sends every RGB input, with
// '#000000' for the ones the profile does not color.
//
// Colors are gamma-corrected for the device's LEDs
// (vendor.RGB.Corrected with KnownDevice.Vendor.Gamma) before they are
// written; core and protocol keep plain '#RRGGBB'. probe -vendor-color
// sends the raw value; probe -paint goes through the correction.
//
// # Vendor serialization
//
// Provision and PaintInputs hold a per-Source semaphore for the whole
// vendor session, because vendor.Client is not concurrency-safe; waiting
// for the semaphore honors ctx. Core must use a single Source for the
// serialization to apply.
//
// Vendor failures are wrapped by Provision and PaintInputs with the
// sentinels ErrVendorOpen, ErrVendorWrite, ErrVendorRead and
// ErrVendorNoAck (aliases of the internal/vendor ones).
//
// # Stream
//
// Source.Stream(ctx, sink) blocks until ctx is cancelled (returns nil),
// the sink returns an error, or a reader fails (both are propagated).
//
// ErrAccessDenied (alias of device.ErrAccessDenied) is returned wrapped by
// Stream when the OS denies the process an interface (Windows opening
// mouse and keyboard collections exclusively, macOS without Input
// Monitoring permission; see internal/device for how each is matched).
// It is permanent until something changes, unlike an unplug: core must
// not reconnect in a loop.
//
// WithOnStreamOpen registers a callback that Stream calls once, after
// every interface it reads has opened and before any event is delivered,
// with each one (Path, UsagePage, Usage, InterfaceNumber). Only then is
// the keypad connected: if an open fails (e.g. ErrAccessDenied) the
// callback is not called. It lets core log "connected" with what is
// actually read (on Windows, only the Consumer collection 000c:0001, not
// Interfaces[0], which is the mouse one) rather than at discovery.
//
// # Seize
//
// WithSeize defaults to false (no privileges needed). With true, Stream
// fails when the platform does not support seizing instead of silently
// degrading to shared mode: the error wraps ErrSeizeNotImplemented (alias
// of device.ErrSeizeNotImplemented) so core can tell it apart with
// errors.Is and retry in shared mode. With the muted layout, seizing is
// no longer needed.
//
// SeizeSupport reports whether the current build accepts WithSeize(true)
// (does not fail with ErrSeizeNotImplemented), plus a one-line note for
// logs or UI.
package hid
