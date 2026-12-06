// Package events translates raw HID input reports into typed InputEvent
// values matching the keyforge-protocol contract.
//
// Input ids are not derived from the code the keypad emits: the mappers
// receive the device's code table (device.KnownDevice.Codes) through
// StreamAll and translate each usage with it. A keyboard usage missing
// from Codes.Keys is emitted with the generic id key_0x<usage>; a
// Consumer usage missing from Codes.Encoders and Codes.ConsumerKeys is
// ignored.
package events
