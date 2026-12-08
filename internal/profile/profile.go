package profile

const (
	SiteURL     = "https://rustatian.me"
	OGImagePath = "/og_default.png"
	GitHubURL   = "https://github.com/rustatian"
	LinkedInURL = "https://www.linkedin.com/in/rustatian/"
	TwitchURL   = "https://www.twitch.tv/rustatian"
	YouTubeURL  = "https://www.youtube.com/@rustatian"
	Email       = "piashchynski.valery@gmail.com"
)

type Info struct {
	Name     string
	Handle   string
	Role     string
	Bio      string
	Location string
	Timezone string
	Years    string
	Email    string
}

type FeaturedSystem struct {
	ID           string
	Metric       string
	MetricDetail string
	Title        string
	Org          string
	Summary      string
	Stack        string
	Href         string
	Website      string
	WebsiteText  string
	IsOSS        bool
}

type TimelineEntry struct {
	Kind          string // "enterprise" or "oss"
	Date          string
	Role          string
	Org           string
	Body          string
	Bullets       []string
	Stack         string
	Href          string
	HrefText      string
	Website       string
	WebsiteText   string
	Current       bool
	OmitFromPrint bool
}

type SkillGroup struct {
	Key   string
	Value string
}

type SocialItem struct {
	Label  string
	Handle string
	Href   string
}

var Profile = Info{
	Name:     "Valery Piashchynski",
	Handle:   "rustatian",
	Role:     "Staff backend engineer",
	Bio:      "Staff backend engineer in Wrocław. 15+ years building distributed systems, workflow orchestration, and high-throughput runtimes in Go, Python, and Rust.",
	Location: "Wrocław, Poland",
	Timezone: "Europe/Warsaw",
	Years:    "15+",
	Email:    Email,
}

var FeaturedWork = []FeaturedSystem{
	{
		ID:           "roadrunner",
		Metric:       "11M+ installs",
		MetricDetail: "8.5k+ GitHub stars",
		Title:        "RoadRunner application server",
		Org:          "Co-creator and lead maintainer",
		Summary:      "High-throughput Go application server and process manager used across enterprise PHP and Go stacks. Built a custom IPC layer, extensible plugin architecture for 10+ first-party integrations (Kafka, AMQP, gRPC, HTTP, Redis, Temporal), and binary-heap topological scheduling.",
		Stack:        "Go, Kafka, gRPC, AMQP, Temporal, Redis, Docker, pprof",
		Href:         "https://github.com/roadrunner-server/roadrunner",
		Website:      "https://roadrunner.dev",
		WebsiteText:  "roadrunner.dev",
		IsOSS:        true,
	},
	{
		ID:           "rapira",
		Metric:       "1.2M+ req/s",
		MetricDetail: "Rust SAPI · ZTS PHP 8.4-8.7",
		Title:        "Rapira application server",
		Org:          "Co-creator and maintainer",
		Summary:      "Single-process PHP application server and custom C-FFI SAPI runtime written in Rust, embedding thread-safe (ZTS) PHP workers across HTTP and gRPC/Connect pools. Ships classic, worker, and dispatcher modes, distroless container images (up to 80% smaller), and standalone single-file PHP binaries via an in-memory SAPI VFS.",
		Stack:        "Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring",
		Href:         "https://github.com/rapira-rs/rapira",
		Website:      "https://rapira.rs",
		WebsiteText:  "rapira.rs",
		IsOSS:        true,
	},
	{
		ID:           "roche",
		Metric:       "8x faster",
		MetricDetail: "1,500 VMs in 30m at 99% success",
		Title:        "Clinical workflow orchestration",
		Org:          "Roche via SpiralScout",
		Summary:      "Designed a Temporal-based orchestration engine in Python that cut provisioning for 1,500 clinical VMs from 4 hours to 30 minutes. Built the production observability stack across Grafana, Datadog, and Prometheus, plus Rust integration modules on Kubernetes.",
		Stack:        "Python, Temporal, Rust, Kubernetes, PostgreSQL, Grafana, Datadog",
	},
	{
		ID:           "appspace",
		Metric:       "<50ms p99",
		MetricDetail: "3,000+ payloads/sec per node",
		Title:        "Real-time delivery engine",
		Org:          "AppSpace via SpiralScout",
		Summary:      "Engineered a Go, WebSocket, and RabbitMQ delivery engine under strict hardware limits. Built custom scheduling and batching algorithms from scratch to meet the latency budget and led the architecture review.",
		Stack:        "Go, WebSockets, RabbitMQ",
	},
	{
		ID:           "rock",
		Metric:       "Zero shell-out",
		MetricDetail: "In-process Rust pprof parser",
		Title:        "rock continuous profiling library",
		Org:          "Author and maintainer",
		Summary:      "Rust library that decodes Go pprof profiles (zip and pb.gz) end-to-end with mimalloc on Linux. Exposes a single Buffer::decode entry point for HTTP servers ingesting continuous profiles without invoking the Go toolchain.",
		Stack:        "Rust, Protobuf, mimalloc",
		Href:         "https://github.com/rustatian/rock",
		IsOSS:        true,
	},
}

var Timeline = []TimelineEntry{
	{
		Kind: "enterprise",
		Date: "03/2025 - Present",
		Role: "Clinical workflow platform",
		Org:  "Roche via SpiralScout",
		Body: "Designed a Temporal orchestration engine in Python for multi-step clinical workflows, reducing VM provisioning for 1,500 VMs from 4h to 30m (8x faster) at 99% success. Built the production observability stack (Grafana metrics, logs, traces, Datadog, Prometheus) and shipped Rust integration modules on Kubernetes (Rancher) and PostgreSQL.",
		Bullets: []string{
			"Designed a Temporal workflow orchestration engine in Python, cutting provisioning for 1,500 clinical VMs from 4 hours to 30 minutes (8x faster) at 99% reliability.",
			"Built the production observability stack across Grafana (metrics, logs, traces), Datadog, and Prometheus.",
			"Shipped Rust integration modules on Kubernetes (Rancher) and PostgreSQL for cross-team platform dependencies.",
		},
		Stack:   "Python, Temporal, Rust, Kubernetes, PostgreSQL, Grafana, Datadog",
		Current: true,
	},
	{
		Kind: "enterprise",
		Date: "02/2021 - Present",
		Role: "Real-time delivery engine",
		Org:  "AppSpace via SpiralScout",
		Body: "Built a Go, WebSocket, and RabbitMQ real-time engine sustaining 3,000+ payloads/sec per node at sub-50ms p99 under tight hardware limits. Created custom scheduling and batching algorithms from scratch and owned the end-to-end architecture review.",
		Bullets: []string{
			"Built a Go, WebSocket, and RabbitMQ real-time delivery engine sustaining 3,000+ payloads/sec per node at sub-50ms p99 latency under tight hardware constraints.",
			"Engineered custom scheduling and batching algorithms from scratch when off-the-shelf brokers missed the latency budget, and owned the end-to-end architecture review.",
		},
		Stack:   "Go, WebSockets, RabbitMQ",
		Current: true,
	},
	{
		Kind: "oss",
		Date: "03/2018 - Present",
		Role: "Co-creator and lead maintainer",
		Org:  "RoadRunner",
		Body: "Co-created and shipped a Go application server with 11M+ installations and 8.5k+ GitHub stars. Designed a custom IPC layer and plugin system powering 10+ first-party plugins without core changes, and tuned hot paths with binary heaps and topological scheduling.",
		Bullets: []string{
			"Co-created and maintained a Go application server adopted across enterprise PHP and Go stacks (11M+ installations, 8.5k+ GitHub stars).",
			"Designed a custom IPC layer and plugin architecture enabling 10+ first-party integrations (Kafka, AMQP, gRPC, HTTP, Redis, Temporal) without core modifications.",
			"Optimized scheduling hot paths using binary heaps and topological ordering for high throughput on commodity hardware.",
		},
		Stack:       "Go, Kafka, gRPC, AMQP, Temporal, Redis, Docker, pprof",
		Href:        "https://github.com/roadrunner-server/roadrunner",
		HrefText:    "github.com/roadrunner-server/roadrunner",
		Website:     "https://roadrunner.dev",
		WebsiteText: "roadrunner.dev",
		Current:     true,
	},
	{
		Kind: "oss",
		Date: "06/2026 - Present",
		Role: "Co-creator and maintainer",
		Org:  "Rapira",
		Body: "Built a single-process PHP application server and custom C-FFI SAPI runtime in Rust embedding thread-safe (ZTS) PHP 8.4-8.7 workers across HTTP and gRPC/Connect pools, reaching 1.2M+ req/s in dispatcher benchmarks. Shipped distroless container images (up to 80% smaller) and standalone single-file PHP binaries via an in-memory SAPI VFS.",
		Bullets: []string{
			"Co-created a single-process Rust application server and custom C-FFI SAPI embedding ZTS PHP 8.4-8.7 worker threads across HTTP and gRPC/Connect pools, reaching 1.2M+ req/s in dispatcher benchmarks.",
			"Built distroless container images reducing uncompressed image size by up to 80% with full Symfony and Laravel compatibility on read-only filesystems.",
			"Implemented standalone single-file PHP binary packaging via static linking and an in-memory SAPI virtual filesystem for Linux and macOS.",
		},
		Stack:       "Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring",
		Href:        "https://github.com/rapira-rs/rapira",
		HrefText:    "github.com/rapira-rs/rapira",
		Website:     "https://rapira.rs",
		WebsiteText: "rapira.rs",
		Current:     true,
	},
	{
		Kind: "oss",
		Date: "05/2020 - Present",
		Role: "Arch Linux and Hyprland dotfiles",
		Org:  "dotfiles",
		Body: "Daily development workstation setup: Neovim with an isolated Python venv for plugins, a Mason-managed toolchain (LSPs, formatters, linters, DAP adapters) for Go, Rust, Python, and shell, plus Linux tuning (bpftune, uwsm, LACT).",
		Bullets: []string{
			"Maintained an Arch Linux, Hyprland, and Neovim workstation configuration with a Mason-managed Go, Rust, Python, and shell LSP/DAP toolchain.",
		},
		Stack:         "Neovim, Lua, Bash, Hyprland, Arch Linux",
		Href:          "https://github.com/rustatian/dotfiles",
		HrefText:      "github.com/rustatian/dotfiles",
		Current:       true,
		OmitFromPrint: true,
	},
	{
		Kind: "oss",
		Date: "04/2020 - Present",
		Role: "Go pprof profile parser in Rust",
		Org:  "rock",
		Body: "Rust library parsing Go pprof profiles (zip and pb.gz) end-to-end, backed by mimalloc on Linux for low-overhead allocation and continuous HTTP profile ingestion.",
		Bullets: []string{
			"Built an in-process Rust library parsing Go pprof (zip and pb.gz) profiles with mimalloc for continuous HTTP profile ingestion without invoking the Go toolchain.",
		},
		Stack:         "Rust, Protobuf, mimalloc",
		Href:          "https://github.com/rustatian/rock",
		HrefText:      "github.com/rustatian/rock",
		Current:       true,
		OmitFromPrint: true,
	},
	{
		Kind: "oss",
		Date: "12/2017 - Present",
		Role: "Algorithms and data structures in Rust and Go",
		Org:  "Algos",
		Body: "Catalogue of algorithms and data structures split into idiomatic Rust and Go submodules, each with its own tests and benchmarks for studying internals.",
		Bullets: []string{
			"Maintained an idiomatic Rust and Go reference catalogue of algorithms and data structures with isolated test and benchmark suites.",
		},
		Stack:         "Rust, Go",
		Href:          "https://github.com/rustatian/Algos",
		HrefText:      "github.com/rustatian/Algos",
		Current:       true,
		OmitFromPrint: true,
	},
	{
		Kind: "enterprise",
		Date: "03/2018 - 02/2021",
		Role: "Platform modernization",
		Org:  "INTURN via SpiralScout",
		Body: "Migrated a legacy PHP backend to Go, cutting API response times by ~10x and reducing infrastructure spend. Built PostgreSQL to Elasticsearch search pipelines and established the pprof performance-debugging playbook.",
		Bullets: []string{
			"Migrated a legacy PHP backend to Go, cutting API response times by ~10x while lowering infrastructure cost.",
			"Built PostgreSQL-to-Elasticsearch catalog search pipelines and established the team's pprof profiling playbook.",
		},
		Stack: "Go, PostgreSQL, Elasticsearch, Redis, pprof",
	},
	{
		Kind: "enterprise",
		Date: "04/2017 - 03/2018",
		Role: "Senior Go engineer",
		Org:  "Adexin",
		Body: "Architected Go microservices from scratch for a medical voice-to-text transcription system. Built a license issuance backend achieving 90%+ utilization of allocated access slots through optimized scheduling.",
		Bullets: []string{
			"Architected Go microservices from scratch for a medical voice-to-text transcription platform.",
			"Delivered a license issuance backend achieving 90%+ utilization of allocated access slots via optimized scheduling.",
		},
		Stack: "Go",
	},
	{
		Kind: "enterprise",
		Date: "08/2010 - 03/2016",
		Role: "Senior .NET engineer",
		Org:  "Enterprise (NDA)",
		Body: "Built an end-to-end encrypted document exchange system and high-frequency trading algorithms for NYSE and MOEX. Implemented .NET to native C++ interop via P/Invoke and maintained the WCF communication layer.",
		Bullets: []string{
			"Built an end-to-end encrypted document exchange system (server and client) and high-frequency trading algorithms for NYSE and MOEX.",
			"Implemented .NET-to-native C++ interop via P/Invoke and maintained the WCF communication layer.",
		},
		Stack: "C#, .NET, VC++, WCF",
	},
}

var SkillGroups = []SkillGroup{
	{Key: "Languages", Value: "Go (primary), Python, Rust"},
	{Key: "Distributed systems", Value: "Temporal workflow orchestration, event-driven architecture, microservices, in-memory processing"},
	{Key: "Messaging and APIs", Value: "gRPC, REST, Kafka, RabbitMQ, AMQP, WebSockets"},
	{Key: "Cloud and AWS", Value: "Lambda, AgentCore, EC2, RDS, SQS, S3, DynamoDB, CloudWatch, IAM"},
	{Key: "Data stores", Value: "PostgreSQL, Redis, Elasticsearch"},
	{Key: "Infrastructure", Value: "Kubernetes, Docker, Terraform, GitHub Actions, Linux"},
	{Key: "Performance and reliability", Value: "pprof profiling, benchmarking, SLO/SLA design, Prometheus, Grafana, Datadog"},
	{Key: "AI and agents", Value: "OpenAI API, Anthropic Claude, AutoGen, CrewAI"},
}

var Socials = []SocialItem{
	{Label: "GitHub", Handle: "@rustatian", Href: GitHubURL},
	{Label: "LinkedIn", Handle: "/in/rustatian", Href: LinkedInURL},
	{Label: "Twitch", Handle: "twitch.tv/rustatian", Href: TwitchURL},
	{Label: "YouTube", Handle: "@rustatian", Href: YouTubeURL},
}
