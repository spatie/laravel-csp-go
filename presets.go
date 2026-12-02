package csp

// Preset sources ported from spatie/laravel-csp at b878b5f33160822a39129022f28e274d1d3f0808.

// AdobeFonts allows the sources used by AdobeFonts.
type AdobeFonts struct{}

func (AdobeFonts) Configure(p *Policy, nonce string) error {
	p.Add(Connect, "performance.typekit.net")
	p.Add(Font, "use.typekit.net")
	p.Add(Img, Self, "p.typekit.net")
	p.Add(Script, Self, "use.typekit.net")
	p.Add(Style, Self, UnsafeInline, "p.typekit.net", "use.typekit.net")
	return p.Err()
}

// Alchemer allows the sources used by Alchemer.
type Alchemer struct{}

func (Alchemer) Configure(p *Policy, nonce string) error {
	p.Add(Frame, "survey.alchemer.com")
	return p.Err()
}

// Algolia allows the sources used by Algolia.
type Algolia struct{}

func (Algolia) Configure(p *Policy, nonce string) error {
	p.Add(Connect, "https://*.algolia.net", "https://*.algolianet.com", "https://*.algolia.io")
	return p.Err()
}

// Basic allows the sources used by Basic.
type Basic struct{}

func (Basic) Configure(p *Policy, nonce string) error {
	p.Add(Base, Self)
	p.Add(Connect, Self)
	p.Add(Default, Self)
	p.Add(Font, Self)
	p.Add(FormAction, Self)
	p.Add(Frame, Self)
	p.Add(Img, Self)
	p.Add(Media, Self)
	p.Add(Object, None)
	p.Add(Script, Self)
	p.Add(Style, Self)
	p.AddNonce(Script, nonce)
	p.AddNonce(Style, nonce)
	return p.Err()
}

// Bootstrap allows the sources used by Bootstrap.
type Bootstrap struct{}

func (Bootstrap) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Style, Font}, "data:", "https://maxcdn.bootstrapcdn.com")
	p.Add(Img, SchemeDATA)
	return p.Err()
}

// BunnyFonts allows the sources used by BunnyFonts.
type BunnyFonts struct{}

func (BunnyFonts) Configure(p *Policy, nonce string) error {
	p.Add(Style, "fonts.bunny.net")
	p.Add(Font, "fonts.bunny.net")
	return p.Err()
}

// Chargebee allows the sources used by Chargebee.
type Chargebee struct{}

func (Chargebee) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Frame, Script, ScriptElem, StyleElem}, "js.chargebee.com")
	return p.Err()
}

// Clarity allows the sources used by Clarity.
type Clarity struct{}

func (Clarity) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Connect, Script, Img}, "https://*.clarity.ms")
	p.AddTo([]Directive{Connect, Script, Img}, "https://c.bing.com")
	return p.Err()
}

// CloudflareCdn allows the sources used by CloudflareCdn.
type CloudflareCdn struct{}

func (CloudflareCdn) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Style, Script, Font}, "https://cdnjs.cloudflare.com")
	return p.Err()
}

// CloudflareTurnstile allows the sources used by CloudflareTurnstile.
type CloudflareTurnstile struct{}

func (CloudflareTurnstile) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Frame, Script}, "https://challenges.cloudflare.com")
	return p.Err()
}

// CloudflareWebAnalytics allows the sources used by CloudflareWebAnalytics.
type CloudflareWebAnalytics struct{}

func (CloudflareWebAnalytics) Configure(p *Policy, nonce string) error {
	p.Add(Connect, "cloudflareinsights.com")
	p.Add(Script, "static.cloudflareinsights.com")
	return p.Err()
}

// Cookiebot allows the sources used by Cookiebot.
type Cookiebot struct{}

func (Cookiebot) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://consent.cookiebot.com", "https://consentcdn.cookiebot.com", "https://consent.cookiebot.eu", "https://consentcdn.cookiebot.eu")
	p.Add(Connect, "https://consent.cookiebot.com", "https://consentcdn.cookiebot.com", "https://consent.cookiebot.eu", "https://consentcdn.cookiebot.eu")
	p.Add(Frame, "https://consentcdn.cookiebot.com", "https://consentcdn.cookiebot.eu")
	p.Add(Img, "https://imgsct.cookiebot.com")
	p.Add(Style, UnsafeInline)
	return p.Err()
}

// Fathom allows the sources used by Fathom.
type Fathom struct{}

func (Fathom) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Img, Script, Connect}, "cdn.usefathom.com")
	return p.Err()
}

// Featurebase allows the sources used by Featurebase.
type Featurebase struct{}

func (Featurebase) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://do.featurebase.app", "https://sdk.featurebase.app")
	p.Add(Style, "https://do.featurebase.app", "https://fonts.googleapis.com")
	p.Add(Font, "https://fonts.gstatic.com")
	p.Add(Connect, "https://*.featurebase.app", "wss://*.featurebase.app")
	p.Add(Frame, "https://*.featurebase.app")
	p.Add(Img, "https://featurebase.app", "https://*.featurebase.app", "https://*.featurebase-attachments.com", "https://fb-usercontent.fra1.cdn.digitaloceanspaces.com")
	p.Add(Media, "https://*.featurebase.app", "https://*.featurebase-attachments.com")
	return p.Err()
}

// Firebase allows the sources used by Firebase.
type Firebase struct{}

func (Firebase) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://www.gstatic.com", "https://www.googleapis.com")
	p.Add(Connect, "https://fcmregistrations.googleapis.com", "https://firebaseinstallations.googleapis.com", "https://firebase.googleapis.com", "https://fcm.googleapis.com", "https://www.googleapis.com")
	p.Add(Worker, Self)
	return p.Err()
}

// GoogleAds allows the sources used by GoogleAds.
type GoogleAds struct{}

func (GoogleAds) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Connect, Img, Script}, "www.googleadservices.com", "pagead2.googlesyndication.com", "googleads.g.doubleclick.net", "www.google.com")
	p.AddTo([]Directive{Img, Script}, "www.googletagmanager.com")
	p.AddTo([]Directive{Connect, Img}, "google.com")
	p.Add(Connect, "ad.doubleclick.net")
	p.Add(Frame, "www.googletagmanager.com")
	p.AddNonce(Script, nonce)
	return p.Err()
}

// GoogleAnalytics allows the sources used by GoogleAnalytics.
type GoogleAnalytics struct{}

func (GoogleAnalytics) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Connect, Img, Script}, "*.google-analytics.com", "*.analytics.google.com", "*.g.doubleclick.net", "*.google.com", "pagead2.googlesyndication.com")
	p.Add(Frame, "td.doubleclick.net")
	p.AddNonce(Script, nonce)
	return p.Err()
}

// GoogleFonts allows the sources used by GoogleFonts.
type GoogleFonts struct{}

func (GoogleFonts) Configure(p *Policy, nonce string) error {
	p.Add(Style, "fonts.googleapis.com")
	p.Add(Font, "fonts.gstatic.com")
	return p.Err()
}

// GoogleLookerStudio allows the sources used by GoogleLookerStudio.
type GoogleLookerStudio struct{}

func (GoogleLookerStudio) Configure(p *Policy, nonce string) error {
	p.Add(Frame, "https://lookerstudio.google.com")
	return p.Err()
}

// GoogleMaps allows the sources used by GoogleMaps.
type GoogleMaps struct{}

func (GoogleMaps) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://*.googleapis.com", "https://*.gstatic.com", "*.google.com", "https://*.ggpht.com", "*.googleusercontent.com", "blob:")
	p.Add(Img, "https://*.googleapis.com", "https://*.gstatic.com", "*.google.com", "*.googleusercontent.com", "data:")
	p.Add(Frame, "*.google.com")
	p.Add(Connect, "https://*.googleapis.com", "*.google.com", "https://*.gstatic.com", "data:", "blob:")
	p.Add(Font, "https://fonts.gstatic.com")
	p.Add(Style, "https://fonts.googleapis.com")
	p.Add(Worker, "blob:")
	return p.Err()
}

// GoogleRecaptcha allows the sources used by GoogleRecaptcha.
type GoogleRecaptcha struct{}

func (GoogleRecaptcha) Configure(p *Policy, nonce string) error {
	p.Add(Script, "www.google.com/recaptcha/", "www.gstatic.com/recaptcha/")
	p.Add(Frame, "www.google.com/recaptcha/", "recaptcha.google.com/recaptcha/")
	return p.Err()
}

// GoogleTagManager allows the sources used by GoogleTagManager.
type GoogleTagManager struct{}

func (GoogleTagManager) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Connect, Img, Frame, Script}, "*.googletagmanager.com", "*.googleadservices.com")
	p.AddNonce(Script, nonce)
	return p.Err()
}

// GoogleTlds allows the sources used by GoogleTlds.
type GoogleTlds struct{}

func (GoogleTlds) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Connect, Img}, "google.com", "*.google.com", "*.google.ad", "*.google.ae", "*.google.com.af", "*.google.com.ag", "*.google.al", "*.google.am", "*.google.co.ao", "*.google.com.ar", "*.google.as", "*.google.at", "*.google.com.au", "*.google.az", "*.google.ba", "*.google.com.bd", "*.google.be", "*.google.bf", "*.google.bg", "*.google.com.bh", "*.google.bi", "*.google.bj", "*.google.com.bn", "*.google.com.bo", "*.google.com.br", "*.google.bs", "*.google.bt", "*.google.co.bw", "*.google.by", "*.google.com.bz", "*.google.ca", "*.google.cd", "*.google.cf", "*.google.cg", "*.google.ch", "*.google.ci", "*.google.co.ck", "*.google.cl", "*.google.cm", "*.google.cn", "*.google.com.co", "*.google.co.cr", "*.google.com.cu", "*.google.cv", "*.google.com.cy", "*.google.cz", "*.google.de", "*.google.dj", "*.google.dk", "*.google.dm", "*.google.com.do", "*.google.dz", "*.google.com.ec", "*.google.ee", "*.google.com.eg", "*.google.es", "*.google.com.et", "*.google.fi", "*.google.com.fj", "*.google.fm", "*.google.fr", "*.google.ga", "*.google.ge", "*.google.gg", "*.google.com.gh", "*.google.com.gi", "*.google.gl", "*.google.gm", "*.google.gr", "*.google.com.gt", "*.google.gy", "*.google.com.hk", "*.google.hn", "*.google.hr", "*.google.ht", "*.google.hu", "*.google.co.id", "*.google.ie", "*.google.co.il", "*.google.im", "*.google.co.in", "*.google.iq", "*.google.is", "*.google.it", "*.google.je", "*.google.com.jm", "*.google.jo", "*.google.co.jp", "*.google.co.ke", "*.google.com.kh", "*.google.ki", "*.google.kg", "*.google.co.kr", "*.google.com.kw", "*.google.kz", "*.google.la", "*.google.com.lb", "*.google.li", "*.google.lk", "*.google.co.ls", "*.google.lt", "*.google.lu", "*.google.lv", "*.google.com.ly", "*.google.co.ma", "*.google.md", "*.google.me", "*.google.mg", "*.google.mk", "*.google.ml", "*.google.com.mm", "*.google.mn", "*.google.com.mt", "*.google.mu", "*.google.mv", "*.google.mw", "*.google.com.mx", "*.google.com.my", "*.google.co.mz", "*.google.com.na", "*.google.com.ng", "*.google.com.ni", "*.google.ne", "*.google.nl", "*.google.no", "*.google.com.np", "*.google.nr", "*.google.nu", "*.google.co.nz", "*.google.com.om", "*.google.com.pa", "*.google.com.pe", "*.google.com.pg", "*.google.com.ph", "*.google.com.pk", "*.google.pl", "*.google.pn", "*.google.com.pr", "*.google.ps", "*.google.pt", "*.google.com.py", "*.google.com.qa", "*.google.ro", "*.google.ru", "*.google.rw", "*.google.com.sa", "*.google.com.sb", "*.google.sc", "*.google.se", "*.google.com.sg", "*.google.sh", "*.google.si", "*.google.sk", "*.google.com.sl", "*.google.sn", "*.google.so", "*.google.sm", "*.google.sr", "*.google.st", "*.google.com.sv", "*.google.td", "*.google.tg", "*.google.co.th", "*.google.com.tj", "*.google.tl", "*.google.tm", "*.google.tn", "*.google.to", "*.google.com.tr", "*.google.tt", "*.google.com.tw", "*.google.co.tz", "*.google.com.ua", "*.google.co.ug", "*.google.co.uk", "*.google.com.uy", "*.google.co.uz", "*.google.com.vc", "*.google.co.ve", "*.google.co.vi", "*.google.com.vn", "*.google.vu", "*.google.ws", "*.google.rs", "*.google.co.za", "*.google.co.zm", "*.google.co.zw", "*.google.cat")
	return p.Err()
}

// Hcaptcha allows the sources used by Hcaptcha.
type Hcaptcha struct{}

func (Hcaptcha) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Script, Frame, Style, Connect}, "hcaptcha.com", "*.hcaptcha.com")
	return p.Err()
}

// HeapAnalytics allows the sources used by HeapAnalytics.
type HeapAnalytics struct{}

func (HeapAnalytics) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://cdn.heapanalytics.com")
	p.AddTo([]Directive{Img, Connect}, "https://heapanalytics.com")
	return p.Err()
}

// Hireroad allows the sources used by Hireroad.
type Hireroad struct{}

func (Hireroad) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Script, Font, Style}, "*.hireroad.com")
	p.AddTo([]Directive{Script, Font, Style}, "*.vacancy-filler.co.uk")
	p.Add(Font, "data:")
	return p.Err()
}

// HotJar allows the sources used by HotJar.
type HotJar struct{}

func (HotJar) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Frame, Script, Font, Style, Img}, "*.hotjar.com")
	p.AddTo([]Directive{Script, Img}, "https://*.hotjar.io")
	p.Add(Connect, "https://*.hotjar.com", "https://*.hotjar.io", "wss://*.hotjar.com")
	return p.Err()
}

// HubSpot allows the sources used by HubSpot.
type HubSpot struct{}

func (HubSpot) Configure(p *Policy, nonce string) error {
	p.Add(Script, "*.hsadspixel.net")
	p.Add(Script, "*.hs-analytics.net")
	p.Add(Connect, "*.hubapi.com")
	p.AddTo([]Directive{Script, Img, Connect}, "js.hscta.net", "js-eu1.hscta.net")
	p.Add(Img, "no-cache.hubspot.com")
	p.AddTo([]Directive{Script, Img, Connect, Frame}, "*.hubspot.com")
	p.Add(Frame, "*.hs-sites.com", "*.hs-sites-eu1.com")
	p.Add(Script, "static.hsappstatic.net")
	p.Add(Script, "*.usemessages.com")
	p.AddTo([]Directive{Script, Connect}, "*.hs-banner.com")
	p.AddTo([]Directive{Script, Img, Style}, "*.hubspotusercontent00.net", "*.hubspotusercontent10.net", "*.hubspotusercontent20.net", "*.hubspotusercontent30.net", "*.hubspotusercontent40.net")
	p.AddTo([]Directive{Script, Img, Frame}, "*.hubspot.net")
	p.Add(Frame, "play.hubspotvideo.com", "play-eu1.hubspotvideo.com")
	p.AddTo([]Directive{Img, Style}, "cdn2.hubspot.net")
	p.AddTo([]Directive{Script, Connect}, "*.hscollectedforms.net")
	p.Add(Script, "*.hsleadflows.net")
	p.AddTo([]Directive{Script, Img, Frame}, "*.hsforms.net")
	p.AddTo([]Directive{Script, Img, Frame, Connect, Child}, "*.hsforms.com")
	p.Add(Script, "*.hs-scripts.com")
	p.Add(Script, "*.hubspotfeedback.com")
	p.Add(Script, "feedback.hubapi.com")
	p.Add(Script, "feedback-eu1.hubapi.com")
	return p.Err()
}

// Intercom allows the sources used by Intercom.
type Intercom struct{}

func (Intercom) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://app.intercom.io", "https://widget.intercom.io", "https://js.intercomcdn.com")
	p.Add(Connect, "https://via.intercom.io", "https://api.intercom.io", "https://api.au.intercom.io", "https://api.eu.intercom.io", "https://api-iam.intercom.io", "https://api-iam.eu.intercom.io", "https://api-iam.au.intercom.io", "https://api-ping.intercom.io", "https://nexus-websocket-a.intercom.io", "wss://nexus-websocket-a.intercom.io", "https://nexus-websocket-b.intercom.io", "wss://nexus-websocket-b.intercom.io", "https://nexus-europe-websocket.intercom.io", "wss://nexus-europe-websocket.intercom.io", "https://nexus-australia-websocket.intercom.io", "wss://nexus-australia-websocket.intercom.io", "https://uploads.intercomcdn.com", "https://uploads.intercomcdn.eu", "https://uploads.au.intercomcdn.com", "https://uploads.eu.intercomcdn.com", "https://uploads.intercomusercontent.com")
	p.Add(Frame, "https://intercom-sheets.com", "https://www.intercom-reporting.com", "https://www.youtube.com", "https://player.vimeo.com", "https://fast.wistia.net")
	p.Add(Font, "https://js.intercomcdn.com", "https://fonts.intercomcdn.com")
	p.Add(FormAction, "https://intercom.help", "https://api-iam.intercom.io", "https://api-iam.eu.intercom.io", "https://api-iam.au.intercom.io")
	p.Add(Media, "https://js.intercomcdn.com", "https://downloads.intercomcdn.com", "https://downloads.intercomcdn.eu", "https://downloads.au.intercomcdn.com")
	p.Add(Img, "https://js.intercomcdn.com", "https://static.intercomassets.com", "https://downloads.intercomcdn.com", "https://downloads.intercomcdn.eu", "https://downloads.au.intercomcdn.com", "https://uploads.intercomusercontent.com", "https://gifs.intercomcdn.com", "https://video-messages.intercomcdn.com", "https://messenger-apps.intercom.io", "https://messenger-apps.eu.intercom.io", "https://messenger-apps.au.intercom.io", "https://*.intercom-attachments-1.com", "https://*.intercom-attachments.eu", "https://*.au.intercom-attachments.com", "https://*.intercom-attachments-2.com", "https://*.intercom-attachments-3.com", "https://*.intercom-attachments-4.com", "https://*.intercom-attachments-5.com", "https://*.intercom-attachments-6.com", "https://*.intercom-attachments-7.com", "https://*.intercom-attachments-8.com", "https://*.intercom-attachments-9.com", "https://static.intercomassets.eu", "https://static.au.intercomassets.com")
	return p.Err()
}

// JQuery allows the sources used by JQuery.
type JQuery struct{}

func (JQuery) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://code.jquery.com")
	return p.Err()
}

// JsDelivr allows the sources used by JsDelivr.
type JsDelivr struct{}

func (JsDelivr) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Script, Style, Font, Connect}, "cdn.jsdelivr.net")
	return p.Err()
}

// LaravelPulse allows the sources used by LaravelPulse.
type LaravelPulse struct{}

func (LaravelPulse) Configure(p *Policy, nonce string) error {
	p.Add(Base, Self)
	p.Add(Connect, Self)
	p.Add(Default, None)
	p.Add(Font, "https://fonts.bunny.net/figtree/files/")
	p.Add(FormAction, None)
	p.Add(FrameAncestors, None)
	p.Add(Img, SchemeDATA, "https://gravatar.com/avatar", "https://gravatar.com/avatar/", "https://unavatar.io/")
	p.Add(Style, UnsafeInline, "https://fonts.bunny.net/css")
	p.Add(Script, UnsafeInline, UnsafeEval)
	return p.Err()
}

// Maze allows the sources used by Maze.
type Maze struct{}

func (Maze) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://snippet.maze.co")
	p.Add(Connect, "https://api.maze.co", "https://prompts.maze.co")
	p.Add(Frame, "https://t.maze.co")
	return p.Err()
}

// MetaPixel allows the sources used by MetaPixel.
type MetaPixel struct{}

func (MetaPixel) Configure(p *Policy, nonce string) error {
	p.Add(Script, "connect.facebook.net")
	p.AddTo([]Directive{Frame, FormAction, Img, Connect}, "www.facebook.com")
	return p.Err()
}

// Plain allows the sources used by Plain.
type Plain struct{}

func (Plain) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://chat.cdn-plain.com")
	p.Add(Connect, "https://chat.uk.plain.com", "https://prod-uk-services-attachm-attachmentsuploadbucket2-1l2e4906o2asm.s3.eu-west-2.amazonaws.com")
	p.Add(Style, "https://fonts.googleapis.com")
	p.Add(Img, "https://prod-uk-services-workspac-workspacefilespublicbuck-vs4gjqpqjkh6.s3.amazonaws.com", "https://prod-uk-services-attachm-attachmentsbucket28b3ccf-uwfssb4vt2us.s3.eu-west-2.amazonaws.com", "https://i0.wp.com")
	return p.Err()
}

// PlausibleAnalytics allows the sources used by PlausibleAnalytics.
type PlausibleAnalytics struct{}

func (PlausibleAnalytics) Configure(p *Policy, nonce string) error {
	p.Add(Script, "plausible.io")
	p.Add(Connect, "plausible.io")
	return p.Err()
}

// Posthog allows the sources used by Posthog.
type Posthog struct{}

func (Posthog) Configure(p *Policy, nonce string) error {
	p.Add(Script, "*.posthog.com")
	p.AddTo([]Directive{Script, ScriptElem}, "eu-assets.i.posthog.com", "us-assets.i.posthog.com")
	p.Add(Connect, "eu.i.posthog.com", "us.i.posthog.com")
	return p.Err()
}

// Rollbar allows the sources used by Rollbar.
type Rollbar struct{}

func (Rollbar) Configure(p *Policy, nonce string) error {
	p.Add(Connect, "https://api.rollbar.com")
	p.Add(Script, "https://cdn.rollbar.com")
	return p.Err()
}

// Sentry allows the sources used by Sentry.
type Sentry struct{}

func (Sentry) Configure(p *Policy, nonce string) error {
	p.Add(Connect, "https://*.ingest.de.sentry.io", "https://*.ingest.us.sentry.io")
	p.AddTo([]Directive{Worker, Child}, Self, SchemeBLOB)
	return p.Err()
}

// Stripe allows the sources used by Stripe.
type Stripe struct{}

func (Stripe) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Frame, Script}, "https://connect-js.stripe.com")
	p.AddTo([]Directive{Frame, Script}, "https://js.stripe.com")
	p.Add(Img, "data:")
	p.Add(Img, "https://*.stripe.com")
	return p.Err()
}

// SurveyMonkey allows the sources used by SurveyMonkey.
type SurveyMonkey struct{}

func (SurveyMonkey) Configure(p *Policy, nonce string) error {
	p.Add(Frame, "https://www.surveymonkey.com")
	return p.Err()
}

// ThereThere allows the sources used by ThereThere.
type ThereThere struct{}

func (ThereThere) Configure(p *Policy, nonce string) error {
	p.Add(Script, "https://files.there-there.app")
	p.Add(Frame, "https://there-there.app")
	p.Add(Connect, "https://there-there.app", "wss://there-there.app")
	p.Add(Style, UnsafeInline)
	return p.Err()
}

// TicketTailor allows the sources used by TicketTailor.
type TicketTailor struct{}

func (TicketTailor) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Frame, Script}, "https://www.tickettailor.com")
	p.AddTo([]Directive{Frame, Script, Font, Img, Connect, Object, Style}, "https://cdn.tickettailor.com")
	return p.Err()
}

// Tolt allows the sources used by Tolt.
type Tolt struct{}

func (Tolt) Configure(p *Policy, nonce string) error {
	p.Add(Script, "cdn.tolt.io")
	return p.Err()
}

// TrackJs allows the sources used by TrackJs.
type TrackJs struct{}

func (TrackJs) Configure(p *Policy, nonce string) error {
	p.Add(Connect, "capture.trackjs.com")
	p.Add(Img, "usage.trackjs.com")
	p.Add(Script, "cdn.trackjs.com")
	p.Add(ScriptElem, "cdn.trackjs.com", "js.trackjs.com", "cdn.trackjs.com")
	return p.Err()
}

// Vimeo allows the sources used by Vimeo.
type Vimeo struct{}

func (Vimeo) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Script, Frame}, "player.vimeo.com")
	p.Add(Connect, "vimeo.com")
	p.Add(Img, "*.vimeocdn.com")
	return p.Err()
}

// VisualWebsiteOptimizer allows the sources used by VisualWebsiteOptimizer.
type VisualWebsiteOptimizer struct{}

func (VisualWebsiteOptimizer) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Script, Img, Connect}, "blob:", "https://dev.visualwebsiteoptimizer.com")
	return p.Err()
}

// Whereby allows the sources used by Whereby.
type Whereby struct{}

func (Whereby) Configure(p *Policy, nonce string) error {
	p.AddTo([]Directive{Script, Frame}, "https://*.whereby.com")
	return p.Err()
}
