package main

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
