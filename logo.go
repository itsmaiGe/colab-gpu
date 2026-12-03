package main

import "encoding/base64"

// Official Google Colab interlocking golden-amber infinity mark (24x24, transparent bg).
const colabLogoSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">` +
	`<path fill="#E8710A" d="M4.54 9.46L2.19 7.1a6.93 6.93 0 0 0 0 9.79l2.36-2.36a3.59 3.59 0 0 1-.01-5.07z"/>` +
	`<path fill="#F9AB00" d="M2.19 7.1L4.54 9.46a3.59 3.59 0 0 1 5.08 0l1.71-2.93h-.01l-.01-.01a6.93 6.93 0 0 0-9.12.58z"/>` +
	`<path fill="#F9AB00" d="M11.34 17.46a6.93 6.93 0 0 1-9.15-.57l2.36-2.36a3.59 3.59 0 0 0 5.08 0l1.71 2.93z"/>` +
	`<path fill="#E8710A" d="M12 7.1a6.93 6.93 0 0 0 0 9.79l2.36-2.36a3.59 3.59 0 1 1 5.08-5.08L21.8 7.1A6.93 6.93 0 0 0 12 7.1z"/>` +
	`<path fill="#F9AB00" d="M21.81 7.1l-2.36 2.36a3.59 3.59 0 0 1-5.08 5.08L12 16.9a6.93 6.93 0 0 0 9.81-9.8z"/>` +
	`<path fill="#E8710A" d="M12.66 6.53l-1.33 2.27a3.6 3.6 0 0 1 1.32 1.33l1.34-2.27a6.9 6.9 0 0 0-1.33-1.33z"/>` +
	`<path fill="#E8710A" d="M12.66 17.47a6.9 6.9 0 0 1-1.33-1.33l1.33-2.27a3.6 3.6 0 0 0 1.33 1.33l-1.33 2.27z"/>` +
	`</svg>`

// colabLogoDataURI is registered on both Metadata.Logo (CPA sidebar & Plugins list)
// and AuthProvider.Entries[].Logo (Auth Files, OAuth, and Quota cards).
var colabLogoDataURI = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(colabLogoSVG))
