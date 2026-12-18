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
		Summary:      "Co-created and lead the architecture, roadmap, and releases of a high-throughput Go application server and process manager used across enterprise PHP and Go stacks. Designed the zero-alloc custom IPC layer, extensible plugin runtime for 10+ first-party integrations (Kafka, AMQP, gRPC, HTTP, Redis, Temporal), binary-heap topological scheduling, and custom profilers in Rust alongside Go pprof profiling and debugging.",
		Stack:        "Go, Rust, Kafka, gRPC, AMQP, Temporal, Redis, Docker, pprof",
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
		Summary:      "Co-created and lead the core Rust runtime and custom C-FFI SAPI of a single-process PHP application server embedding thread-safe (ZTS) PHP workers across HTTP and gRPC/Connect pools. Built an in-memory PHP SAPI VFS with standalone ELF/Mach-O binary packaging, drove LLVM PGO and perf-guided optimizations (-84% ZTS RSS, up to 59.6M KV ops/s), and created a multi-VM paired A/B Google Cloud benchmark suite.",
		Stack:        "Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring, PGO",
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
		Summary:      "Architected and delivered a Temporal-based clinical orchestration engine in Python/Rust (integrating Temporal Rust SDK Core) that cut provisioning for 1,500 clinical VMs from 4 hours to 30 minutes. Led end-to-end integrations with Roche's internal Mercury platform and built the production observability stack across Grafana, Datadog, and Prometheus on Kubernetes.",
		Stack:        "Python, Temporal, Rust, Kubernetes, PostgreSQL, Grafana, Datadog",
	},
	{
		ID:           "appspace",
		Metric:       "<50ms p99",
		MetricDetail: "20k WS · 3k+ payloads/s on 1 GB RAM",
		Title:        "Real-time delivery engine",
		Org:          "AppSpace via SpiralScout",
		Summary:      "Spearheaded a core real-time Go, WebSocket, and RabbitMQ delivery subsystem powering AppSpace's platform. Sustained 20,000 concurrent WebSocket connections and 3,000+ payloads/sec per node at sub-50ms p99 inside a 1 GB RAM footprint with zero memory or goroutine leaks, using custom scheduling and batching algorithms.",
		Stack:        "Go, WebSockets, RabbitMQ",
	},
	{
		ID:           "rock",
		Metric:       "Zero shell-out",
		MetricDetail: "In-process Rust pprof parser",
		Title:        "rock continuous profiling library",
		Org:          "Author and maintainer",
		Summary:      "Authored and maintain a Rust library that decodes Go pprof profiles (zip and pb.gz) end-to-end with mimalloc on Linux. Exposes a single Buffer::decode entry point for HTTP servers ingesting continuous profiles without invoking the Go toolchain.",
		Stack:        "Rust, Protobuf, mimalloc",
		Href:         "https://github.com/rustatian/rock",
		IsOSS:        true,
	},
}

var Timeline = []TimelineEntry{
	{
		Kind: "enterprise",
		Date: "03/2025 - Present",
		Role: "Senior Rust/Python engineer",
		Org:  "Roche via SpiralScout",
		Body: "Architected and led a Temporal orchestration engine in Python/Rust for multi-step clinical workflows, reducing provisioning for 1,500 VMs from 4h to 30m (8x faster) at 99% success. Engineered Temporal Rust SDK Core integrations, built integrations with the internal Mercury platform on Kubernetes (Rancher) and PostgreSQL, and delivered the production observability stack (Grafana metrics, logs, traces, Datadog, Prometheus).",
		Bullets: []string{
			"Architected and led a Temporal workflow orchestration engine in Python/Rust from design to production, cutting provisioning for 1,500 clinical VMs from 4 hours to 30 minutes (8x faster) at 99% reliability.",
			"Engineered Temporal Rust SDK Core integration and delivered platform integrations with Roche's internal Mercury platform on Kubernetes (Rancher) and PostgreSQL.",
			"Built and operated the production observability stack across Grafana (metrics, logs, traces), Datadog, and Prometheus for workflow reliability and incident response.",
		},
		Stack:   "Python, Temporal, Rust, Kubernetes, PostgreSQL, Grafana, Datadog",
		Current: true,
	},
	{
		Kind: "enterprise",
		Date: "02/2021 - 03/2025",
		Role: "Senior Go engineer",
		Org:  "AppSpace via SpiralScout",
		Body: "Spearheaded a core real-time delivery subsystem (Go, WebSockets, RabbitMQ) powering AppSpace's platform. Sustained 20,000 concurrent WebSocket connections and 3,000+ payloads/sec per node at sub-50ms p99 on 1 GB RAM with zero leaks, designing custom scheduling and batching algorithms and leading architecture reviews.",
		Bullets: []string{
			"Spearheaded a core Go, WebSocket, and RabbitMQ real-time delivery subsystem powering AppSpace's platform, sustaining 20,000 concurrent WebSocket connections and 3,000+ payloads/sec per node at sub-50ms p99 on 1 GB RAM with zero leaks.",
			"Led architecture reviews, capacity planning, and production reliability, engineering custom scheduling and batching algorithms from scratch when off-the-shelf brokers missed latency and memory budgets.",
		},
		Stack: "Go, WebSockets, RabbitMQ",
	},
	{
		Kind: "oss",
		Date: "03/2018 - Present",
		Role: "Co-creator and lead maintainer",
		Org:  "RoadRunner",
		Body: "Co-created and direct the architecture, roadmap, and releases of a Go application server with 11M+ installations and 8.5k+ GitHub stars. Designed the custom IPC layer (zero-alloc tiered buffer pools, writev) and plugin runtime powering 10+ first-party integrations, drove Go profiling, debugging, and hot-path optimization (binary-heap topological scheduling), and built custom profilers in Rust.",
		Bullets: []string{
			"Co-created and direct architecture, technical roadmap, and releases for a Go application server adopted across enterprise PHP and Go stacks (11M+ installations, 8.5k+ GitHub stars).",
			"Designed the custom IPC protocol (tiered buffer pools, zero-alloc frame reuse, writev) and plugin runtime enabling 10+ first-party integrations (Kafka, AMQP, gRPC, HTTP, Redis, Temporal) without core changes.",
			"Drove Go CPU/memory profiling, production debugging, and hot-path optimization (binary-heap topological scheduling, pprof), and built custom profilers in Rust for low-overhead continuous profile analysis.",
		},
		Stack:       "Go, Rust, Kafka, gRPC, AMQP, Temporal, Redis, Docker, pprof",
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
		Body: "Co-created and lead the Rust runtime and custom C-FFI SAPI for a single-process PHP application server embedding ZTS PHP 8.4-8.7 workers across HTTP and gRPC/Connect pools (81-84% lower RSS vs NTS, 1.2M+ req/s dispatcher throughput). Built an in-memory PHP SAPI VFS with standalone ELF/Mach-O binary packaging, drove perf-guided optimizations (LLVM PGO, sharded KV up to 59.6M ops/s, async Fibers, Linux THP mitigation), and created a multi-VM paired A/B Google Cloud benchmark suite.",
		Bullets: []string{
			"Co-created and lead a single-process Rust application server and custom C-FFI SAPI embedding ZTS PHP 8.4-8.7 workers across HTTP and gRPC/Connect pools, cutting RSS by 81-84% vs NTS and reaching 1.2M+ req/s.",
			"Built an in-memory PHP SAPI VFS and custom ELF/Mach-O single-file binary packager for Linux and macOS, accelerating VFS file operations by up to 10x over disk.",
			"Drove perf and flamegraph-guided optimizations (x86_64/arm64 LLVM PGO, sharded KV up to 59.6M ops/s, pooled Fibers, THP memory reduction) and built a multi-VM Google Cloud paired A/B benchmark suite.",
		},
		Stack:       "Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring, PGO",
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
		Body: "Authored and maintain a Rust library parsing Go pprof profiles (zip and pb.gz) end-to-end, backed by mimalloc on Linux for low-overhead allocation and continuous HTTP profile ingestion.",
		Bullets: []string{
			"Authored and maintain an in-process Rust library parsing Go pprof (zip and pb.gz) profiles with mimalloc for continuous HTTP profile ingestion without invoking the Go toolchain.",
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
		Role: "Senior Go engineer",
		Org:  "INTURN via SpiralScout",
		Body: "Led the migration of a legacy PHP backend to Go microservices from design through rollout, cutting API latency by ~10x and lowering infrastructure spend. Engineered real-time PostgreSQL-to-Elasticsearch streaming ingestion pipelines, drove search indexing and relational database optimizations, and established the team's production Go CPU/memory profiling, debugging, and pprof optimization playbook.",
		Bullets: []string{
			"Led the legacy PHP-to-Go microservices migration from design through production rollout, cutting API latency by ~10x while reducing infrastructure cost.",
			"Engineered real-time PostgreSQL-to-Elasticsearch streaming pipelines and drove catalog indexing, search query, and PostgreSQL schema/query optimizations.",
			"Directed production Go CPU/memory profiling, root-cause debugging, and hot-path optimization with pprof, establishing the engineering team's performance playbook.",
		},
		Stack: "Go, PostgreSQL, Elasticsearch, Redis, pprof",
	},
	{
		Kind: "enterprise",
		Date: "04/2017 - 03/2018",
		Role: "Senior Go engineer",
		Org:  "Adexin",
		Body: "Architected greenfield Go microservices from design to production on Linux for a medical speech-to-text transcription platform. Delivered the PostgreSQL/Redis-backed license issuance and slot-scheduling backend, achieving 90%+ utilization of allocated access slots and profiling service bottlenecks with pprof.",
		Bullets: []string{
			"Architected and delivered greenfield Go microservices end-to-end on Linux for a medical speech-to-text transcription platform backed by PostgreSQL and Redis.",
			"Designed and shipped the license issuance and scheduling backend, achieving 90%+ utilization of allocated access slots while driving latency and memory tuning with pprof.",
		},
		Stack: "Go, PostgreSQL, Redis, pprof, Linux, Speech-to-Text",
	},
	{
		Kind: "enterprise",
		Date: "08/2010 - 03/2016",
		Role: "Senior .NET engineer",
		Org:  "Enterprise (NDA)",
		Body: "Designed and delivered an end-to-end encrypted document exchange system (server and client) and low-latency high-frequency trading algorithms for NYSE and MOEX. Built the .NET-to-native C++ interop bridge via P/Invoke and maintained the WCF communication layer.",
		Bullets: []string{
			"Designed and delivered an end-to-end encrypted client/server document exchange system and low-latency high-frequency trading algorithms for NYSE and MOEX.",
			"Built and maintained the .NET-to-native C++ interop layer via P/Invoke and the production WCF communication stack.",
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
