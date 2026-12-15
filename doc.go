// Package kumo ports Cloudflare's Kumo design system to the native MyGo
// retained UI, without a WebView, HTML or JavaScript.
//
// Build components inside a MyGo view. The application owns mutable
// state in ui.Signals, and element callbacks handle user events:
//
//	kumo.Button("Deploy", kumo.ButtonOptions{Variant: kumo.ButtonPrimary}).
//		OnClick(app.deploy)
//	kumo.Input(app.name, kumo.InputOptions{
//		FieldOptions: kumo.FieldOptions{Label: "Name"},
//		Placeholder: "my-worker",
//	})
//
// Call theme.Apply at the window root, and put the styled content inside
// theme.Follow to track appearance, contrast and text scale. Store app
// state outside that subtree so it survives changes in appearance.
package kumo
