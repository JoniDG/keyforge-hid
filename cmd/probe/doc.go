// Command probe lists HID devices visible to the host. With -stream
// it opens the first recognized device's input interfaces and dumps
// activity until interrupted.
//
// Default mode with -events: opens every interface declared by the
// device's registry entry in parallel and emits decoded
// protocol.InputEvent JSON lines (keyboard + encoder, merged into one
// output stream).
//
// Single-interface mode (with -usage or -path): opens just that one
// interface — hex dump by default, JSON events with -events. Useful
// for debugging unrecognized layouts.
//
// Paint mode (-paint 'key_0x68=#ff0000,...') sets input LEDs by input id
// through hid.Source.PaintInputs, the same call keyforge-core uses, so
// colors go through the gamma correction.
//
// Vendor mode talks to the recognized device's vendor-specific interface
// instead. It does not need sudo on macOS:
//
//   - -provision writes the KeyForge layout; -factory-layout undoes it
//     (back to Ctrl+A on every key).
//   - -vendor-slots reads the input slots of layer 0.
//   - -vendor-slot SLOT=TT:C1C2C3[,...] writes single slots (hex; for
//     experiments, within the verified indices).
//   - -vendor-effect <off|static|breath|trigger|spectrum|user> changes the
//     light effect.
//   - -vendor-color LED:RRGGBB lights one key with the raw value
//     (switches the effect to user first).
//
// Vendor changes persist in the keypad; -vendor-effect spectrum goes back
// to the factory rainbow.
//
// Probe asks the platform to seize HID devices by default so the OS
// stops receiving their reports in parallel; pass -shared to keep
// the legacy behavior (e.g. to verify that a keypad's keystrokes
// reach the OS in parallel with our decoder).
//
// This is a development helper; not part of the production binaries.
package main
