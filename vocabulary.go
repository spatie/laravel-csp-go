package csp

// Directive identifies a supported Content Security Policy directive.
type Directive string

const (
	Base                    Directive = "base-uri"
	BlockAllMixedContent    Directive = "block-all-mixed-content"
	Child                   Directive = "child-src"
	Connect                 Directive = "connect-src"
	Default                 Directive = "default-src"
	Font                    Directive = "font-src"
	FormAction              Directive = "form-action"
	Frame                   Directive = "frame-src"
	FrameAncestors          Directive = "frame-ancestors"
	Img                     Directive = "img-src"
	Manifest                Directive = "manifest-src"
	Media                   Directive = "media-src"
	Object                  Directive = "object-src"
	Plugin                  Directive = "plugin-types"
	Prefetch                Directive = "prefetch-src"
	Report                  Directive = "report-uri"
	ReportTo                Directive = "report-to"
	RequireTrustedTypesFor  Directive = "require-trusted-types-for"
	Sandbox                 Directive = "sandbox"
	Script                  Directive = "script-src"
	ScriptAttr              Directive = "script-src-attr"
	ScriptElem              Directive = "script-src-elem"
	Style                   Directive = "style-src"
	StyleAttr               Directive = "style-src-attr"
	StyleElem               Directive = "style-src-elem"
	TrustedTypes            Directive = "trusted-types"
	UpgradeInsecureRequests Directive = "upgrade-insecure-requests"
	WebRtc                  Directive = "webrtc-src"
	Worker                  Directive = "worker-src"
)

func (d Directive) valid() bool {
	switch d {
	case Base, BlockAllMixedContent, Child, Connect, Default, Font, FormAction, Frame, FrameAncestors, Img, Manifest, Media, Object, Plugin, Prefetch, Report, ReportTo, RequireTrustedTypesFor, Sandbox, Script, ScriptAttr, ScriptElem, Style, StyleAttr, StyleElem, TrustedTypes, UpgradeInsecureRequests, WebRtc, Worker:
		return true
	}
	return false
}

// CSP keywords include their required quotes. Raw policy names remain unquoted.
const (
	AllowDuplicates            = "'allow-duplicates'"
	None                       = "'none'"
	ReportSample               = "'report-sample'"
	ScriptKeyword              = "'script'"
	Self                       = "'self'"
	StrictDynamic              = "'strict-dynamic'"
	UnsafeEval                 = "'unsafe-eval'"
	UnsafeHashes               = "'unsafe-hashes'"
	UnsafeInline               = "'unsafe-inline'"
	UnsafeWebAssemblyExecution = "'wasm-unsafe-eval'"
)

// Source expression schemes.
const (
	SchemeBLOB  = "blob:"
	SchemeDATA  = "data:"
	SchemeHTTP  = "http:"
	SchemeHTTPS = "https:"
	SchemeWS    = "ws:"
	SchemeWSS   = "wss:"
)
