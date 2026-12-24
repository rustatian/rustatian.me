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

type TimelineEntry struct {
	Kind          string // "enterprise" or "oss"
	Date          string
	Role          string
	Org           string
	Location      string
	Metric        string
	MetricDetail  string
	MetricBar     string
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

type Certification struct {
	Title        string
	Issuer       string
	Issued       string
	CredentialID string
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
	Role:     "Senior Software Engineer · Python, Go, Rust",
	Bio:      "Senior software engineer working across Python, Go, and Rust on platform infrastructure, orchestration, and distributed systems. Core maintainer of RoadRunner (12M+ Composer installs) and creator of Rapira (Rust SAPI runtime for ZTS PHP). Currently building clinical workflow platform infrastructure at Roche and agentic AI tooling in Python.",
	Location: "Wrocław, Poland",
	Timezone: "Europe/Warsaw",
	Years:    "10+",
	Email:    Email,
}

var Timeline = []TimelineEntry{
	{
		Kind:         "enterprise",
		Date:         "03/2025 - Present",
		Role:         "Senior Python/Rust Software Engineer",
		Org:          "Roche",
		Location:     "Wrocław · Remote",
		Metric:       "8x faster",
		MetricDetail: "1,500 VMs · 4h -> 30m · 99% completion",
		MetricBar:    "bar-roche",
		Body:         "Platform engineering for a clinical workflows product covering orchestration, observability, and cross-language service integration.",
		Bullets: []string{
			"Designed a Temporal-based orchestration engine in Python for multi-step clinical workflows; cut parallel provisioning of a 1,500-VM fleet from 4 hours to 30 minutes (8x faster) at 99% end-to-end completion.",
			"Built the production observability stack end-to-end across Grafana (metrics, logs, traces), Datadog, and Prometheus for unified service and on-call telemetry.",
			"Engineered Temporal Rust SDK Core integrations and built integrations with the internal Mercury platform on Kubernetes (Rancher) and PostgreSQL.",
		},
		Stack:   "Python, Rust, Temporal, Kubernetes, Rancher, PostgreSQL, Grafana, Datadog, Prometheus",
		Current: true,
	},
	{
		Kind:     "enterprise",
		Date:     "03/2018 - Present",
		Role:     "Technical Lead Golang / Python Developer",
		Org:      "Spiral Scout",
		Location: "Wrocław · Remote",
		Body:     "Long-term technical leadership across Go microservices, RoadRunner, low-level performance engineering, and AI/agentic Python modernization.",
		Bullets: []string{
			"Technical Lead Golang (03/2023 - Present): Lead developer of RoadRunner (12M+ installs); design high-performance microservices architectures and resolve low-level production performance issues across PostgreSQL, Redis, RabbitMQ, Kafka, and Temporal.",
			"Python Developer (10/2024 - Present): Modernize existing processes with AI; build agent tools, autonomous agents, RAG pipelines, and AutoGen, CrewAI, and LangChain integrations.",
			"Senior Golang Software Engineer (03/2018 - 03/2023): Built Go microservices architectures from scratch on GNU/Linux, drove Rust adoption, and owned low-level performance debugging.",
		},
		Stack:   "Go, Python, Rust, PostgreSQL, Redis, Kafka, RabbitMQ, Temporal, AutoGen, CrewAI, LangChain",
		Current: true,
	},
	{
		Kind:         "enterprise",
		Date:         "03/2022 - Present",
		Role:         "Senior Go Software Engineer",
		Org:          "Appspace",
		Location:     "Part-time · Wrocław · Remote",
		Metric:       "<50ms p99",
		MetricDetail: "3,000+ payloads/s per node",
		MetricBar:    "bar-appspace",
		Body:         "Real-time messaging infrastructure built with Go for high-throughput, low-latency event delivery under strict hardware constraints.",
		Bullets: []string{
			"Built a Go, WebSocket, and RabbitMQ real-time messaging engine sustaining 3,000+ payloads/sec per node at sub-50ms p99 under strict hardware limits.",
			"Designed custom scheduling and batching algorithms from scratch when off-the-shelf brokers missed the latency budget, holding tail latency inside target at full load.",
			"Owned end-to-end architecture reviews for the real-time delivery system.",
		},
		Stack:   "Go, WebSocket, RabbitMQ, GCP",
		Current: true,
	},
	{
		Kind:         "enterprise",
		Date:         "03/2018 - 03/2022",
		Role:         "Senior Software Engineer",
		Org:          "INTURN",
		Location:     "Remote",
		Metric:       "~10x faster",
		MetricDetail: "Legacy PHP -> Go API response times",
		MetricBar:    "bar-inturn",
		Body:         "Backend modernization, Go migration, search infrastructure, and production performance debugging.",
		Bullets: []string{
			"Migrated a legacy PHP backend to Go microservices, delivering ~10x lower API response times and reducing infrastructure costs.",
			"Built PostgreSQL-to-Elasticsearch pipelines powering full-text search across the platform catalog.",
			"Resolved production latency bottlenecks with pprof profiling and established the team's performance-debugging playbook.",
		},
		Stack: "Go, PostgreSQL, Elasticsearch, pprof",
	},
	{
		Kind:     "enterprise",
		Date:     "10/2016 - 03/2018",
		Role:     "Golang Developer",
		Org:      "Adexin LLC",
		Location: "Minsk · Hybrid",
		Body:     "Backend services, messaging pipelines, and applied machine learning across Go, Python, and C#.",
		Bullets: []string{
			"Developed backend applications across Go, Python, and C#.",
			"Implemented messaging pipelines with NATS, Amazon SQS, and RabbitMQ for inter-service communication.",
			"Built ML prototypes with TensorFlow and Keras; placed 180th among 2,000+ participants in the ODS Data Science contest.",
		},
		Stack: "Go, Python, C#, NATS, SQS, RabbitMQ, TensorFlow, Keras",
	},
	{
		Kind:         "oss",
		Date:         "03/2018 - Present",
		Role:         "Core maintainer",
		Org:          "RoadRunner",
		Metric:       "12M+ installs",
		MetricDetail: "8.5k+ GitHub stars · Go + Endure",
		MetricBar:    "bar-roadrunner",
		Body:         "Core maintainer of RoadRunner, a high-performance Go-based PHP application server with 12M+ Composer installs and 8.5k+ GitHub stars. Designed the Endure service-container architecture, zero-alloc IPC layer, and leak-free plugin runtime powering gRPC, OpenTelemetry, HTTP, Kafka, AMQP, Redis, and Temporal integrations.",
		Bullets: []string{
			"Lead architecture, roadmap, and releases for a Go-based PHP application server with 12M+ Composer installs and 8.5k+ GitHub stars.",
			"Designed the Endure service-container architecture, zero-alloc IPC layer, and leak-free plugin runtime powering gRPC, OpenTelemetry, HTTP, Kafka, AMQP, Redis, and Temporal integrations.",
			"Drove Go CPU/memory profiling and hot-path optimization (binary-heap topological scheduling, pprof), alongside custom profiling tools in Rust.",
		},
		Stack:       "Go, Rust, Endure, gRPC, OpenTelemetry, Kafka, AMQP, Temporal, Redis, pprof",
		Href:        "https://github.com/roadrunner-server/roadrunner",
		HrefText:    "github.com/roadrunner-server/roadrunner",
		Website:     "https://roadrunner.dev",
		WebsiteText: "roadrunner.dev",
		Current:     true,
	},
	{
		Kind:         "oss",
		Date:         "06/2026 - Present",
		Role:         "Creator and maintainer",
		Org:          "Rapira",
		Metric:       "1.2M+ req/s",
		MetricDetail: "Rust SAPI · ZTS PHP 8.4-8.7 · -84% RSS",
		MetricBar:    "bar-rapira",
		Body:         "Creator and maintainer of a single-process Rust application server and custom C-FFI SAPI embedding thread-safe (ZTS) PHP 8.4-8.7 workers across HTTP and gRPC/Connect pools (81-84% lower RSS vs NTS, 1.2M+ req/s dispatcher throughput). Built an in-memory PHP SAPI VFS with standalone ELF/Mach-O packaging, LLVM PGO optimizations, and a multi-VM GCE paired A/B benchmark suite.",
		Bullets: []string{
			"Created and maintain a single-process Rust runtime and custom C-FFI SAPI embedding ZTS PHP 8.4-8.7 workers across HTTP and gRPC/Connect pools (-81% to -84% RSS vs NTS, 1.2M+ req/s).",
			"Built an in-memory PHP SAPI VFS and standalone ELF/Mach-O single-file binary packager for Linux and macOS.",
			"Drove perf and flamegraph-guided optimizations (LLVM PGO, sharded KV up to 59.6M ops/s, pooled Fibers) and built a multi-VM Google Cloud paired A/B benchmark suite.",
		},
		Stack:       "Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring, PGO",
		Href:        "https://github.com/rapira-rs/rapira",
		HrefText:    "github.com/rapira-rs/rapira",
		Website:     "https://rapira.rs",
		WebsiteText: "rapira.rs",
		Current:     true,
	},
}

var Certifications = []Certification{
	{
		Title:        "Certificate of completion: Claude 101",
		Issuer:       "Anthropic",
		Issued:       "Mar 2026",
		CredentialID: "3kwbzdhw7e3n",
	},
	{
		Title:        "Claude Code in Action",
		Issuer:       "Anthropic",
		Issued:       "Mar 2026",
		CredentialID: "mvavpokftwcg",
	},
}

var SkillGroups = []SkillGroup{
	{Key: "Languages", Value: "Python, Go, Rust"},
	{Key: "Orchestration and distributed systems", Value: "Temporal, Temporal Rust SDK Core, microservices, event-driven architecture"},
	{Key: "Messaging and APIs", Value: "gRPC, WebSocket, REST, Kafka, RabbitMQ, AMQP, NATS, SQS"},
	{Key: "Data stores", Value: "PostgreSQL, Redis, Elasticsearch"},
	{Key: "Infrastructure and cloud", Value: "Kubernetes (Rancher), Docker, GCP, AWS, Linux, Terraform, GitHub Actions"},
	{Key: "Observability and performance", Value: "Grafana, Datadog, Prometheus, OpenTelemetry, pprof, perf, flamegraphs"},
	{Key: "AI and agents", Value: "AutoGen, CrewAI, LangChain, RAG pipelines, Anthropic Claude, OpenAI"},
}

var Socials = []SocialItem{
	{Label: "GitHub", Handle: "@rustatian", Href: GitHubURL},
	{Label: "LinkedIn", Handle: "/in/rustatian", Href: LinkedInURL},
	{Label: "Twitch", Handle: "twitch.tv/rustatian", Href: TwitchURL},
	{Label: "YouTube", Handle: "@rustatian", Href: YouTubeURL},
}
