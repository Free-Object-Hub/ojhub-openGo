package main

/*
 * Loader 1.40
 *
 * Author: Claude code, with prompts and patches from MIOBOMB (2026)
 *
 * Ojhub Loader, the thing that injects the needed html tags for loading
 * different versions of the site into the index route. Before you is the go implementation of the site loader.
 * Unlike the nodejs loader it can inject custom tags for each version,
 * hence version 1.10 in openGo.
 * For understanding: in nodejs the "/" route had all tags hardcoded and just substituted
 * the cookie with the version into them, this broke 0.97.33 in Chromium browsers, that's no longer the case here.
 *
 * Merging openRust improvements back into openGo:
 * - two independent statuses instead of one (lifecycle + technical build state)
 * - two tables: live versions on top (including incompile — they don't build,
 *   but are not "dead" in the sense of lost media), lostmedia below
 * - a full HTML page instead of a fragment (as it always was in openGo)
 * - asset{} struct for CSS/JS preserved as is, no hardcoding strings
 * - column order of the table (ver, status, date, desc) preserved as in the original openGo
 * - escaping via html.EscapeString kept everywhere, even where redundant
 * - CLI_VER is now actually used as the default version, with fallback to "stable"
 *   instead of panicking if the version in CLI_VER doesn't exist
 * - fixed the bug with cookie clearing (was: cli_ver='\'\'' — a literal string of
 *   escaped quotes instead of an empty value)
 */

import (
	"fmt"
	"html"
	"net/http"
	"os"
)

// LifecycleStatus — where the version is in the product lifecycle
type LifecycleStatus string

const (
	LifecycleDev       LifecycleStatus = "dev"
	LifecycleStable    LifecycleStatus = "stable"
	LifecycleSupported LifecycleStatus = "supported"
	LifecycleLegacy    LifecycleStatus = "legacy"
	LifecycleArchived  LifecycleStatus = "archived"
)

// BuildState — technical build state of a specific version
type BuildState string

const (
	StateWorking   BuildState = "working"
	StateIncompile BuildState = "incompile"
	StateLostMedia BuildState = "lostmedia"
)

type asset struct {
	Href  string
	Query string
	Defer bool
}

type clientVersion struct {
	Ver, Date, Desc string
	Lifecycle       LifecycleStatus
	State           BuildState
	CSS             []asset
	JS              []asset
	Extra           []string
}

// isWorking — a client version is clickable in the loader only if it actually builds and runs.
// Incompile versions are visible (on top, alive), but have no button — as before in Go.
func (v clientVersion) isWorking() bool {
	return v.State == StateWorking
}

var versions = []clientVersion{

	{
		Ver: "0.99.2", Date: "?? ??? 2026", Desc: "",
		Lifecycle: LifecycleDev, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=24"},
		},
		JS: []asset{
			{Href: "core.min.js", Query: "?ver=42", Defer: true},
		},
		Extra: []string{
			//`<link rel="preload" href="/cli/0.99.1/main.css?ver=24" as="style">`,
			//`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			//`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			//`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.99.1", Date: "6 Dec 2026", Desc: "",
		Lifecycle: LifecycleStable, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=24"},
		},
		JS: []asset{
			{Href: "core.min.js", Query: "?ver=42", Defer: true},
		},
		Extra: []string{
			`<link rel="preload" href="/cli/0.99.1/main.css?ver=24" as="style">`,
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.99", Date: "27 Now 2026", Desc: "GHE 2.2 based",
		Lifecycle: LifecycleSupported, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=24"},
		},
		JS: []asset{
			{Href: "core.min.js", Query: "?ver=2", Defer: true},
		},
		Extra: []string{
			`<link rel="preload" href="/cli/0.99/main.css?ver=24" as="style">`,
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.99_BETA4", Date: "?? ??? 2026", Desc: "JUST A BETA",
		Lifecycle: LifecycleDev, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=23"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=36", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=36", Defer: true},
			{Href: "ojhub.js", Query: "?ver=36", Defer: true},
		},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.99_BETA3", Date: "?? ??? 2026", Desc: "JUST A BETA",
		Lifecycle: LifecycleDev, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=23"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=33", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=33", Defer: true},
			{Href: "ojhub.js", Query: "?ver=33", Defer: true},
		},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.99_BETA2", Date: "?? ??? 2026", Desc: "JUST A BETA",
		Lifecycle: LifecycleDev, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=23"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=33", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=33", Defer: true},
			{Href: "ojhub.js", Query: "?ver=33", Defer: true},
		},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.99_BETA1", Date: "?? ??? 2026", Desc: "JUST A BETA",
		Lifecycle: LifecycleDev, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=23"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=33", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=33", Defer: true},
			{Href: "ojhub.js", Query: "?ver=33", Defer: true},
		},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.98.2", Date: "8 Oct 2026", Desc: "portfolio init AND easy-css init",
		Lifecycle: LifecycleLegacy, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=22"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=31", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=33", Defer: true},
			{Href: "ojhub.js", Query: "?ver=34", Defer: true},
		},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.98.1", Date: "15 Sep 2026", Desc: "GHE 2.2 and Jails init",
		Lifecycle: LifecycleLegacy, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=21"},
			{Href: "window.css", Query: "?ver=21"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=29", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=29", Defer: true},
			{Href: "ojhub.js", Query: "?ver=28", Defer: true},
		},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.98", Date: "28 Aug 2026", Desc: "",
		Lifecycle: LifecycleLegacy, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=21"},
			{Href: "window.css", Query: "?ver=21"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=29", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=29", Defer: true},
			{Href: "ojhub.js", Query: "?ver=29", Defer: true},
		},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwu8Zf.woff2">`,
			`<link rel="preload" as="font" type="font/woff2" crossorigin href="https://fonts.gstatic.com/s/unbounded/v12/Yq6W-LOTXCb04q32xlpwv8ZfrxE.woff2">`,
		},
	},

	{
		Ver: "0.97.8", Date: "?? ??? 2026", Desc: "openRust AND action write init, broken at now",
		Lifecycle: LifecycleLegacy, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=21"},
			{Href: "window.css", Query: "?ver=20"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=23", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=24", Defer: true},
			{Href: "ojhub.js", Query: "?ver=24", Defer: true},
		},
	},

	{
		// p.10: the Go loader stopped being maintained with the release of openRust, and at that point
		// 0.97.7 was still a raw build — so not Stable/working, but Legacy+Incompile.
		Ver: "0.97.7", Date: "27 Jul 2026", Desc: "openGo init",
		Lifecycle: LifecycleLegacy, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=20"},
			{Href: "window.css", Query: "?ver=20"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=23", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=24", Defer: true},
			{Href: "ojhub.js", Query: "?ver=24", Defer: true},
		},
	},

	{
		// p.2: nodejs-based dead versions remain in the top table as Incompile,
		// and don't fall into lostmedia — their media is not lost, they just don't build.
		Ver: "0.97.6", Date: "16 Jun 2026", Desc: "latest nodejs-based",
		Lifecycle: LifecycleArchived, State: StateIncompile,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=20"},
			{Href: "window.css", Query: "?ver=20"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=21", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=21", Defer: true},
			{Href: "ojhub.js", Query: "?ver=22", Defer: true},
		},
	},

	{
		Ver: "0.97.5", Date: "10 Jun 2026", Desc: "nodejs-based",
		Lifecycle: LifecycleArchived, State: StateIncompile,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=20"},
			{Href: "window.css", Query: "?ver=20"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=21", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=21", Defer: true},
			{Href: "ojhub.js", Query: "?ver=22", Defer: true},
		},
	},

	{
		Ver: "0.97.4", Date: "9 Jun 2026", Desc: "newHelper.js 2.1 release",
		Lifecycle: LifecycleArchived, State: StateLostMedia,
	},

	{
		Ver: "0.97.33", Date: "31 Jan 2026", Desc: "latest-php",
		Lifecycle: LifecycleArchived, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=20"},
			{Href: "window.css", Query: "?ver=20"},
		},
		JS: []asset{
			{Href: "newHelper.js", Query: "?ver=21", Defer: true},
			{Href: "nhConfig.js", Query: "?ver=21", Defer: true},
		},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.googleapis.com">`,
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link href="https://fonts.googleapis.com/css2?family=Comfortaa:wght@300..700&family=Unbounded:wght@200..900&display=swap" rel="stylesheet">`,
			`<link href="https://fonts.googleapis.com/css2?family=Comfortaa:wght@300..700&family=Huninn&family=Manrope:wght@200..800&family=News+Cycle:wght@400;700&family=Unbounded:wght@200..900&display=swap" rel="stylesheet">`,
		},
	},

	{Ver: "0.97.32", Date: "23 Jan 2026", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.97.31", Date: "2 Jan 2026", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.97.3", Date: "20 Dec 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{
		Ver: "0.97.2", Date: "6 Dec 2025", Desc: "",
		Lifecycle: LifecycleArchived, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=20"},
			{Href: "window.css", Query: "?ver=20"},
		},
		JS: []asset{
			{Href: "newHelper202.js", Query: "?helper=21", Defer: true},
			{Href: "nhConfig.js", Query: "?helper=21", Defer: true},
			{Href: "ojhub.js", Query: "?ver=21", Defer: true},
		},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.googleapis.com">`,
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link href="https://fonts.googleapis.com/css2?family=Comfortaa:wght@300..700&family=Unbounded:wght@200..900&display=swap" rel="stylesheet">`,
			`<link href="https://fonts.googleapis.com/css2?family=Comfortaa:wght@300..700&family=Huninn&family=Manrope:wght@200..800&family=News+Cycle:wght@400;700&family=Unbounded:wght@200..900&display=swap" rel="stylesheet">`,
		},
	},

	{Ver: "0.97.1", Date: "26 Nov 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{
		Ver: "0.97.02", Date: "17 Nov 2025", Desc: "",
		Lifecycle: LifecycleArchived, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=20"},
			{Href: "window.css", Query: "?ver=20"},
		},
		JS: []asset{
			{Href: "newHelper202.js", Query: "?helper=21", Defer: true},
			{Href: "nhConfig.js", Query: "?helper=21", Defer: true},
			{Href: "ojhub.js", Query: "?helper=21", Defer: true},
		},
		Extra: []string{},
	},

	{Ver: "0.97", Date: "17 Nov 2025", Desc: "newHelper.js 2.0 release", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{
		Ver: "0.96.3", Date: "12 Sep 2025", Desc: "wiki isnt working",
		Lifecycle: LifecycleArchived, State: StateWorking,
		CSS: []asset{
			{Href: "main.css", Query: "?ver=18"},
			{Href: "window.css", Query: "?ver=18"},
		},
		JS: []asset{
			{Href: "ojhub.js", Query: "?ver=19&helper", Defer: true},
		},
	},

	{Ver: "0.96.2", Date: "10 Sep 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.96.1", Date: "3 Sep 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.96", Date: "20 Aug 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.95.4", Date: "14 Aug 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.95.3", Date: "12 Aug 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.95.2", Date: "10 Aug 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.95.1", Date: "20 Jul 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.95", Date: "19 Jul 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{
		Ver: "0.942", Date: "1 Jul 2025", Desc: "accounts and profiles isnt working",
		Lifecycle: LifecycleArchived, State: StateWorking,
		CSS: []asset{{Href: "main.css", Query: "?ver=18"}},
		JS:  []asset{{Href: "ojhub.js", Query: "?ver=18&helper", Defer: true}},
		Extra: []string{
			`<link rel="preconnect" href="https://fonts.googleapis.com">`,
			`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`,
			`<link href="https://fonts.googleapis.com/css2?family=Archivo+Narrow:ital,wght@0,400..700;1,400..700&family=Huninn&family=Unbounded:wght@200..900&display=swap" rel="stylesheet">`,
		},
	},

	{Ver: "0.941", Date: "8 Jun 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.94", Date: "1 Jun 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.932", Date: "23 May 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.931", Date: "21 May 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.93", Date: "21 May 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.922", Date: "17 May 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.913", Date: "2 Apr 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.91", Date: "22 Mar 2025", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{Ver: "0.9", Date: "4 Sep 2024", Desc: "", Lifecycle: LifecycleArchived, State: StateLostMedia},

	{
		Ver: "GHE1.9", Date: "24 Nov 2024", Desc: "GDPS Helper 1.901, not object hub, patched for protocol V133R3",
		Lifecycle: LifecycleArchived, State: StateWorking,
		CSS: []asset{{Href: "main.css"}},
		JS:  []asset{{Href: "newHelper.js", Defer: true}},
		Extra: []string{
			`<style id="stule">:root{--color-main:rgb(157,97,42);--color-light:rgb(255,134,0);--color-weekly:rgb(189,99,0);--color-weekly-alpha:rgba(189,99,0,.6);--color-black:rgb(29,28,22);--color-black-alpha:rgba(29,28,22,.6);--color-profile:rgb(32,31,24);--color-profile-alpha:rgba(32,31,24,.6);}</style>`,
			`<script defer>setTimeout(()=>document.body.style="background-color:rgb(12,12,3)",100)</script>`,
		},
	},

	{
		Ver: "0.8", Date: "28 Aug 2024", Desc: "Initial release",
		Lifecycle: LifecycleArchived, State: StateWorking,
		CSS: []asset{{Href: "main.css"}},
		JS:  []asset{{Href: "newHelper.js", Defer: true}},
		Extra: []string{
			`<script defer>setTimeout(()=>document.body.style="background-color:rgb(8,3,12)",100)</script>`,
		},
	},

	{
		Ver: "GH1.8", Date: "24 Aug 2024", Desc: "Just GDPS Helper lostmedia version",
		Lifecycle: LifecycleArchived, State: StateWorking,
		CSS: []asset{{Href: "main.css"}},
		JS:  []asset{{Href: "newHelper.js", Defer: true}},
		Extra: []string{
			`<script defer>setTimeout(()=>document.body.style="background-color:rgb(8,3,12)",100)</script>`,
		},
	},

	{
		Ver: "GH1.7.1", Date: "8 Jun 2024", Desc: "GDPS Helper 1.7.1, not object hub",
		Lifecycle: LifecycleArchived, State: StateWorking,
		CSS: []asset{{Href: "main.css"}},
		JS:  []asset{{Href: "newHelper.js", Defer: true}},
		Extra: []string{
			`<script defer>setTimeout(()=>document.body.style="background-color:rgb(12,12,3)",100)</script>`,
		},
	},

	//
}

func findVersion(v string) (clientVersion, bool) {
	for _, x := range versions {
		if x.Ver == v {
			return x, true
		}
	}
	return clientVersion{}, false
}

var LoaderDefVer = os.Getenv("CLI_VER")

// p.9: CLI_VER is now actually read (like in openRust default_ver/default_version),
// but without panicking if the version isn't there — just fallback to "stable", the server shouldn't
// crash due to a typo in an env var.
func defaultVer() string {
	if v := LoaderDefVer; v != "" {
		if _, ok := findVersion(v); ok {
			return v
		}
	}
	return "stable"
}

func lifecycleLabel(l LifecycleStatus) string {
	switch l {
	case LifecycleDev:
		return "dev"
	case LifecycleStable:
		return "stable"
	case LifecycleSupported:
		return "supported"
	case LifecycleLegacy:
		return "legacy"
	case LifecycleArchived:
		return "archived"
	}
	return string(l)
}

func stateLabel(s BuildState) string {
	switch s {
	case StateWorking:
		return "working"
	case StateIncompile:
		return "incompile"
	case StateLostMedia:
		return "lostmedia"
	}
	return string(s)
}

// renderRow — one table row, column order as in the original openGo:
// ver | status | date | desc. Since there are now two statuses — both go into one "status"
// cell, separated by a slash, so as not to break the original column order.
func renderRow(v clientVersion) string {
	status := fmt.Sprintf("%s / %s", lifecycleLabel(v.Lifecycle), stateLabel(v.State))

	verCell := html.EscapeString(v.Ver)
	if v.isWorking() {
		verCell = fmt.Sprintf(
			`<button class=loginbtn onclick="(document.cookie='cli_ver=%s;path=/;max-age=%d');location.pathname=''">%s</button>`,
			html.EscapeString(v.Ver), 60*60*24*365, html.EscapeString(v.Ver),
		)
	}
	isStable := ""
	if v.Ver == getEnv("CLI_VER", "0.97.7") {
		isStable = " class=frameprofile"
	}

	return fmt.Sprintf(
		`<tr%s><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>`,
		isStable, verCell, html.EscapeString(status), html.EscapeString(v.Date), html.EscapeString(v.Desc),
	)
}

// CliLoader — p.4: a full standalone page, as it was in openGo
// (unlike the Rust variant there's no need to change behavior here — it's already like that).
func CliLoader(w http.ResponseWriter, r *http.Request) {
	if q := r.URL.Query().Get("ver"); q != "" {
		if v, ok := findVersion(q); ok && v.isWorking() {
			http.SetCookie(w, &http.Cookie{
				Name:   "cli_ver",
				Value:  v.Ver,
				Path:   "/",
				MaxAge: 60 * 60 * 24 * 365,
			})
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
	}

	current := defaultVer()
	if c, err := r.Cookie("cli_ver"); err == nil {
		if _, ok := findVersion(c.Value); ok {
			current = c.Value
		}
	}

	var alive, lost string

	for _, v := range versions {
		if v.State == StateLostMedia {
			lost += renderRow(v)
		} else {
			alive += renderRow(v)
		}
	}

	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
	<meta charset="utf-8">
		<meta property="og:title" content="Object Hub Loader">
		<meta property="og:description" content="Open any historic version of our site!">
		<meta property="og:image" content="%s/imgs/hubbig.png">
	<meta name="viewport" content="width=device-width,initial-scale=1.0">
	<title>OJHUB LOADER v1.40</title>
		<style>
		:root{
		--def-font:16px; --def-btn-size:16px;
		--def-border:8px; --def-border-large:16px; --def-border-small:4px;
		--def-text-indent:8px;
		--color-bg:#090609; --color-main:#612a9d; --color-light:#8200ff;
		--color-white:#DFD3EB;
		}
		html,body{margin:0}
		body{background:var(--color-bg);color:var(--color-white);font-family:system-ui,sans-serif;font-size:var(--def-font)}
		h1,h2{font-family:system-ui,sans-serif;font-weight:bold;margin:.5em 0;text-align:center}
		h1{font-size:calc(var(--def-font)*2)}
		h2{font-size:calc(var(--def-font)*1.5)}
		p{font-size:var(--def-font);margin:var(--def-text-indent) 0;color:var(--color-white)}
		table{border-collapse:collapse}
		th,td{font-size:var(--def-font);color:var(--color-white);padding:4px 8px;text-align:left;vertical-align:top;overflow-wrap:anywhere}
		th{font-weight:bold}
		.loginbtn{padding:calc(var(--def-btn-size)*.5) calc(var(--def-btn-size)*.75);border:none;border-radius:calc(var(--def-btn-size)*.5);background:var(--color-main);color:var(--color-white);font-size:var(--def-font);cursor:pointer}
		.loginbtn:hover{background:var(--color-light)}
		</style>
	<link rel=stylesheet href="./cli/%s/main.css">
</head>
<body style="display:flex;justify-content:center;align-items:center;min-height:100vh;flex-direction:column;background:var(--color-bg, #090609)">
	<h1>OJHUB LOADER v1.40</h1>
	<p>selected: %s</p>

	<h2>Avaliable</h2>
	<table border="1">
		<tr><th>ver</th><th>status</th><th>date</th><th>desc</th></tr>
		<tr>
			<td><button class=loginbtn onclick="(document.cookie='cli_ver=;path=/;max-age=0');location.pathname=''">stable</button></td>
			<td></td><td></td><td></td>
		</tr>
		%s
	</table>

	<h2>Lost media</h2>
	<table border="1">
		<tr><th>ver</th><th>status</th><th>date</th><th>desc</th></tr>
		%s
	</table>
</body>
</html>`, HELPER_URL, html.EscapeString(current), html.EscapeString(current), alive, lost)
}
