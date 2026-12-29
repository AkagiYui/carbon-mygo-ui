// Package carbon implements Carbon 11 components for MyGo native views.
//
// Create a UI with New, then call Apply once inside the view or put a subtree
// in Scope. Components attach to the current parent. Editable state belongs
// to the caller in ui.Signal values. Keep it outside conditional view builders
// when it should survive a remount. All sizes are device-independent pixels.
//
// Use the returned element's Style method to override widget defaults.
// Import the optional fonts package to register IBM Plex at app startup.
// The icons package supplies Carbon SVGs for buttons and native ui.Icon.
//
// This is an independent community implementation of the Carbon Design System.
package carbon
