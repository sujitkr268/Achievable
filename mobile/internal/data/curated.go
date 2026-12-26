package data

import (
	"fmt"
	"math"
	"time"

	"campushive/mobile/internal/api"
)

type Shelf struct {
	Slug        string
	Name        string
	Description string
	Group       string
}

var Shelves = []Shelf{
	{Slug: "dsa", Name: "DSA & Problem Solving", Description: "Sheets, judges, patterns, visualisers", Group: "Foundations"},
	{Slug: "cs-core", Name: "CS Core", Description: "OS, DBMS, networks, OOP", Group: "Foundations"},
	{Slug: "system-design", Name: "System Design", Description: "Primers, case studies, deep dives", Group: "Foundations"},
	{Slug: "tools-workflow", Name: "Tools & Workflow", Description: "Git, terminal, editors, AI coding", Group: "Build"},
	{Slug: "frontend", Name: "Frontend", Description: "HTML, CSS, JavaScript, frameworks", Group: "Build"},
	{Slug: "backend", Name: "Backend", Description: "APIs, auth, servers, queues", Group: "Build"},
	{Slug: "design", Name: "Design", Description: "Inspiration, fonts, icons, UI kits", Group: "Build"},
	{Slug: "ai-engineering", Name: "AI Engineering", Description: "Agents, RAG, evals, inference", Group: "Build"},
	{Slug: "agent-skills", Name: "Agent Skills", Description: "SKILL.md skills, safety-reviewed", Group: "Build"},
	{Slug: "ai-ml", Name: "AI & ML", Description: "Maths, deep learning, LLMs, research", Group: "Foundations"},
	{Slug: "mobile", Name: "Mobile", Description: "Android, iOS, Flutter, React Native", Group: "Build"},
	{Slug: "data", Name: "Data", Description: "SQL, databases, analytics, pipelines", Group: "Build"},
	{Slug: "cloud-devops", Name: "Cloud & DevOps", Description: "Linux, Docker, Kubernetes, CI/CD", Group: "Build"},
	{Slug: "security", Name: "Security", Description: "Web security, CTFs, networks", Group: "Build"},
	{Slug: "jobs-interviews", Name: "Jobs & Interviews", Description: "OAs, resumes, mock rounds", Group: "Career"},
	{Slug: "open-source-programs", Name: "Open Source & Programs", Description: "First PRs, GSoC, LFX, hackathons", Group: "Career"},
	{Slug: "hit-makaut", Name: "HIT & MAKAUT Core", Description: "PYQs, NPTEL MOOCs, MAR points, semester notes", Group: "Foundations"},
}

func ShelfName(slug string) string {
	for _, s := range Shelves {
		if s.Slug == slug {
			return s.Name
		}
	}
	return slug
}

func ResourceBySlug(slug string) (Resource, bool) {
	for _, r := range Resources {
		if r.Slug == slug {
			return r, true
		}
	}
	return Resource{}, false
}

type PathStep struct {
	StepTitle     string
	Description   string
	ShelfSlug     string
	ResourceSlugs []string
}

type LearningPath struct {
	Slug     string
	Title    string
	Subtitle string
	Audience string
	Duration string
	Steps    []PathStep
}

var LearningPaths = []LearningPath{
	{
		Slug:     "cs-foundations",
		Title:    "CS Foundations",
		Subtitle: "Build rock-solid computer science fundamentals from scratch.",
		Audience: "1st–2nd year students & self-taught devs",
		Duration: "8–12 weeks",
		Steps: []PathStep{
			{
				StepTitle:     "1. Programming & Problem Solving",
				Description:   "Start with Harvard CS50x for broad CS intuition, then master developer tooling with MIT Missing Semester.",
				ShelfSlug:     "cs-core",
				ResourceSlugs: []string{"harvard-cs50", "missing-semester"},
			},
			{
				StepTitle:     "2. Core Systems: Hardware to OS",
				Description:   "Understand how computers execute code, manage memory, and schedule threads.",
				ShelfSlug:     "cs-core",
				ResourceSlugs: []string{"nand2tetris", "ostep"},
			},
			{
				StepTitle:     "3. Data Structures & Algorithms",
				Description:   "Practice core patterns systematically instead of random grinding.",
				ShelfSlug:     "dsa",
				ResourceSlugs: []string{"striver-a2z-dsa-sheet", "visualgo"},
			},
		},
	},
	{
		Slug:     "full-stack-builder",
		Title:    "Full-Stack Builder",
		Subtitle: "Go from HTML/CSS to shipping production web apps with databases.",
		Audience: "Builders & hackathon participants",
		Duration: "6–10 weeks",
		Steps: []PathStep{
			{
				StepTitle:     "1. Frontend Fundamentals",
				Description:   "Learn semantic HTML, modern CSS, JavaScript, and React by building real projects.",
				ShelfSlug:     "frontend",
				ResourceSlugs: []string{"the-odin-project", "mdn-web-docs"},
			},
			{
				StepTitle:     "2. Backend, APIs & SQL",
				Description:   "Master REST/GraphQL, authentication, and relational database queries.",
				ShelfSlug:     "backend",
				ResourceSlugs: []string{"full-stack-open", "sqlbolt"},
			},
			{
				StepTitle:     "3. Design & Deployment",
				Description:   "Polish your UI and learn containers so your projects look and run like production software.",
				ShelfSlug:     "design",
				ResourceSlugs: []string{"refactoring-ui", "docker-getting-started"},
			},
		},
	},
	{
		Slug:     "ai-engineer",
		Title:    "AI Engineer",
		Subtitle: "From neural network math to RAG, agents, and LLM inference.",
		Audience: "Developers building with LLMs & ML systems",
		Duration: "6–8 weeks",
		Steps: []PathStep{
			{
				StepTitle:     "1. Deep Learning from First Principles",
				Description:   "Understand backpropagation and transformers visually and in PyTorch.",
				ShelfSlug:     "ai-ml",
				ResourceSlugs: []string{"3blue1brown-neural-networks", "karpathy-neural-networks-zero-to-hero"},
			},
			{
				StepTitle:     "2. Agents, RAG & Tooling",
				Description:   "Design reliable agent loops, evals, and portable MCP/SKILL.md integrations.",
				ShelfSlug:     "ai-engineering",
				ResourceSlugs: []string{"anthropic-building-effective-agents", "mcp-servers-directory"},
			},
			{
				StepTitle:     "3. LLM Serving & Performance",
				Description:   "Read the foundational papers behind modern fast inference engines.",
				ShelfSlug:     "ai-engineering",
				ResourceSlugs: []string{"flashattention-2-paper", "orca-continuous-batching"},
			},
		},
	},
	{
		Slug:     "interview-career",
		Title:    "Interviews & Open Source",
		Subtitle: "Prepare for coding rounds, system design, and OSS fellowships.",
		Audience: "Internship & new-grad applicants",
		Duration: "4–8 weeks",
		Steps: []PathStep{
			{
				StepTitle:     "1. Pattern-Based DSA & Mock Rounds",
				Description:   "Cover high-yield patterns and practice explaining solutions out loud.",
				ShelfSlug:     "dsa",
				ResourceSlugs: []string{"neetcode-150", "pramp-mock-interviews"},
			},
			{
				StepTitle:     "2. System Design & Resumes",
				Description:   "Learn scaling trade-offs and tighten your resume before applying.",
				ShelfSlug:     "system-design",
				ResourceSlugs: []string{"system-design-primer", "tech-interview-handbook"},
			},
			{
				StepTitle:     "3. Open Source Contributions",
				Description:   "Land your first merged PRs ahead of GSoC, LFX, and Outreachy.",
				ShelfSlug:     "open-source-programs",
				ResourceSlugs: []string{"first-contributions", "good-first-issue"},
			},
		},
	},
}

type StudentDeal struct {
	ID       string
	Provider string
	Title    string
	Category string
	Badge    string
	IsFree   bool
	Region   string
	Summary  string
	URL      string
}

var DealCategories = []string{
	"All",
	"AI tools",
	"Code & cloud",
	"Design",
	"Courses & productivity",
	"Food",
	"Shopping",
	"Travel",
	"Music & video",
}

var StudentDeals = []StudentDeal{
	{ID: "google-ai-plus", Provider: "Google", Title: "Google AI Plus student plan", Category: "AI tools", Badge: "Free for 1 year", IsFree: true, Region: "Worldwide", Summary: "Gemini Advanced, NotebookLM Plus, and 2 TB Google One storage for verified students.", URL: "https://one.google.com"},
	{ID: "github-student-pack", Provider: "GitHub", Title: "GitHub Student Developer Pack", Category: "Code & cloud", Badge: "Free", IsFree: true, Region: "Worldwide", Summary: "Free GitHub Pro, Copilot, DigitalOcean credits, Namecheap domain, Frontend Masters, and 70+ partner offers.", URL: "https://education.github.com/pack"},
	{ID: "figma-education", Provider: "Figma", Title: "Figma for Education", Category: "Design", Badge: "Free", IsFree: true, Region: "Worldwide", Summary: "Figma Professional, FigJam, and Dev Mode completely free for verified students and educators.", URL: "https://www.figma.com/education/"},
	{ID: "spotify-student", Provider: "Spotify", Title: "Spotify Premium Student", Category: "Music & video", Badge: "Student price", IsFree: false, Region: "Worldwide", Summary: "Half-price Premium Individual for college students with SheerID verification.", URL: "https://www.spotify.com/student/"},
	{ID: "jetbrains-student", Provider: "JetBrains", Title: "JetBrains All Products Pack", Category: "Code & cloud", Badge: "Free", IsFree: true, Region: "Worldwide", Summary: "IntelliJ IDEA Ultimate, PyCharm Pro, WebStorm, CLion, and DataGrip free with .edu or ISIC.", URL: "https://www.jetbrains.com/community/education/"},
	{ID: "cursor-student", Provider: "Perplexity / AI", Title: "Perplexity Pro Student Discount", Category: "AI tools", Badge: "Student price", IsFree: false, Region: "Worldwide", Summary: "Discounted Pro access for deep research, citations, and multi-model switching.", URL: "https://www.perplexity.ai"},
	{ID: "notion-plus", Provider: "Notion", Title: "Notion Plus for Students", Category: "Courses & productivity", Badge: "Free", IsFree: true, Region: "Worldwide", Summary: "Unlimited blocks, file uploads, and 30-day version history free with an academic email.", URL: "https://www.notion.so/product/notion-for-education"},
	{ID: "azure-students", Provider: "Microsoft", Title: "Azure for Students", Category: "Code & cloud", Badge: "Free $100 credit", IsFree: true, Region: "Worldwide", Summary: "$100 in Azure credits + free tier VMs and databases with no credit card required.", URL: "https://azure.microsoft.com/en-us/free/students/"},
	{ID: "canva-campus", Provider: "Canva", Title: "Canva for Campus / Education", Category: "Design", Badge: "Free", IsFree: true, Region: "Worldwide", Summary: "Templates, brand kits, and presentation tools for university clubs and student projects.", URL: "https://www.canva.com/education/"},
	{ID: "apple-music-student", Provider: "Apple", Title: "Apple Music Student + Apple TV+", Category: "Music & video", Badge: "Student price", IsFree: false, Region: "Worldwide", Summary: "Discounted Apple Music subscription that bundles Apple TV+ at no extra charge.", URL: "https://www.apple.com/apple-music/"},
	{ID: "amazon-prime-student", Provider: "Amazon", Title: "Prime Student (6-month trial + 50% off)", Category: "Shopping", Badge: "Student price", IsFree: false, Region: "USA", Summary: "6-month free trial then half-off Prime shipping, Prime Video, and student exclusives.", URL: "https://www.amazon.com/amazonprime"},
	{ID: "student-universe", Provider: "StudentUniverse", Title: "Student flight & rail fares", Category: "Travel", Badge: "Student price", IsFree: false, Region: "Worldwide", Summary: "Verified student airfares and flexible change policies on major international carriers.", URL: "https://www.studentuniverse.com"},
	{ID: "youtube-premium-student-india", Provider: "YouTube", Title: "YouTube Premium Student (India)", Category: "Music & video", Badge: "Student price", IsFree: false, Region: "India", Summary: "Ad-free YouTube + YouTube Music at student pricing (~₹89/mo) with SheerID college ID verification (works with HIT ID).", URL: "https://www.youtube.com/premium/student"},
	{ID: "unidays-food", Provider: "UNiDAYS / Campus Perks", Title: "Student meal & coffee discounts", Category: "Food", Badge: "Student price", IsFree: false, Region: "India", Summary: "10–25% off partner cafes, quick-service restaurants, and delivery passes with student ID.", URL: "https://www.myunidays.com"},
}

type Program struct {
	ID          string
	Title       string
	Organizer   string
	Mode        string
	Status      string
	Timeline    string
	Stipend     string
	Description string
	URL         string
}

var Programs = []Program{
	{ID: "winter-of-code-6", Title: "Winter of Code 6.0", Organizer: "GDG on Campus & Devfolio", Mode: "Online · Devfolio", Status: "Applications open", Timeline: "Dec – Feb", Stipend: "Swag & Mentorship", Description: "Beginner-friendly open-source mentorship program connecting students with curated OSS orgs over winter break.", URL: "https://devfolio.co"},
	{ID: "gsoc-2027", Title: "Google Summer of Code (GSoC)", Organizer: "Google Open Source", Mode: "Online · Global", Status: "Opens soon", Timeline: "Org list Feb · Student apps Mar–Apr", Stipend: "$1,500 – $6,000", Description: "12+ week paid open-source coding program. Start picking an org and merging PRs in December–January.", URL: "https://summerofcode.withgoogle.com"},
	{ID: "lfx-mentorship", Title: "LFX Mentorship (Spring Term)", Organizer: "Linux Foundation / CNCF", Mode: "Online · Global", Status: "Opens soon", Timeline: "Spring apps open Jan–Feb", Stipend: "$3,000 – $6,600", Description: "Work directly with Kubernetes, Prometheus, Meshery, and CNCF maintainers on production cloud-native codebases.", URL: "https://mentorship.lfx.linuxfoundation.org"},
	{ID: "outreachy", Title: "Outreachy Internships", Organizer: "Software Freedom Conservancy", Mode: "Online · Remote", Status: "Seasonal", Timeline: "May & Dec cohorts", Stipend: "$7,000", Description: "Paid remote internships in open source and open science for people subject to systemic bias and underrepresented groups.", URL: "https://www.outreachy.org"},
	{ID: "mlh-fellowship", Title: "MLH Fellowship", Organizer: "Major League Hacking", Mode: "Online · Global", Status: "Applications open", Timeline: "Spring, Summer & Fall", Stipend: "Need-based stipend", Description: "12-week remote externship alternative where fellows contribute to major open-source projects in small pods.", URL: "https://fellowship.mlh.io"},
}

var StaticHackathons = []api.Hackathon{
	{ID: "beachhack-8", Title: "BeachHack Season 8", Organizer: "Christ College of Engineering", Location: "Thrissur, India", Region: "India", DeadlineISO: "2026-12-25T23:59:00+05:30", DeadlineLabel: "Fri, 25 Dec 2026, 11:59 pm IST", URL: "https://www.beachhack.in", Tags: []string{"In-person", "24h", "Students"}},
	{ID: "slay-hacks-2026", Title: "SLAY HACKS 2026", Organizer: "Devpost Community", Location: "Online", Region: "Online", DeadlineISO: "2026-12-26T03:30:00+05:30", DeadlineLabel: "Sat, 26 Dec 2026, 3:30 am IST", URL: "https://slayy-hacks.devpost.com/", Tags: []string{"Online", "Global", "AI"}},
	{ID: "dataforge-esummit", Title: "DataForge (E-Summit 2027)", Organizer: "IIT Roorkee", Location: "Roorkee, India", Region: "India", DeadlineISO: "2026-12-27T23:59:00+05:30", DeadlineLabel: "Sun, 27 Dec 2026, 11:59 pm IST", URL: "https://www.esummit.in/", Tags: []string{"Data & ML", "Campus", "Prizes"}},
	{ID: "uofthacks-14", Title: "UofTHacks 14", Organizer: "University of Toronto", Location: "Toronto, Canada", Region: "Canada", DeadlineISO: "2027-01-04T23:59:00-05:00", DeadlineLabel: "Mon, 4 Jan 2027, 11:59 pm EST", URL: "https://uofthacks.com", Tags: []string{"In-person", "Hardware", "Web"}},
	{ID: "nus-hacknroll", Title: "Hack&Roll 2027", Organizer: "NUS Hackers", Location: "Singapore", Region: "Asia-Pacific", DeadlineISO: "2027-01-07T23:59:00+08:00", DeadlineLabel: "Thu, 7 Jan 2027, 11:59 pm SGT", URL: "https://hacknroll.nushackers.org", Tags: []string{"Asia-Pacific", "24h", "Open"}},
	{ID: "kshitij-iit-kgp", Title: "Kshitij (IIT Kharagpur) Tech & Hack Events", Organizer: "IIT Kharagpur", Location: "Kharagpur, West Bengal (~2h from Haldia)", Region: "India", DeadlineISO: "2027-01-12T23:59:00+05:30", DeadlineLabel: "Tue, 12 Jan 2027, 11:59 pm IST", URL: "https://ktj.in", Tags: []string{"West Bengal", "In-person", "Flagship"}},
	{ID: "srijan-jadavpur", Title: "Srijan (Jadavpur University) Coding & Hacks", Organizer: "Jadavpur University", Location: "Kolkata, West Bengal", Region: "India", DeadlineISO: "2027-01-25T23:59:00+05:30", DeadlineLabel: "Mon, 25 Jan 2027, 11:59 pm IST", URL: "https://www.srijanju.in", Tags: []string{"Kolkata", "West Bengal", "Students"}},
	{ID: "treehacks-2027", Title: "TreeHacks 2027", Organizer: "Stanford University", Location: "Stanford, CA", Region: "USA", DeadlineISO: "2027-01-10T23:59:00-08:00", DeadlineLabel: "Sun, 10 Jan 2027, 11:59 pm PST", URL: "https://treehacks.com", Tags: []string{"In-person", "Travel grants", "Flagship"}},
	{ID: "ethglobal-agentic", Title: "ETHGlobal Agentic Build", Organizer: "ETHGlobal", Location: "Online", Region: "Online", DeadlineISO: "2027-01-15T23:59:00Z", DeadlineLabel: "Fri, 15 Jan 2027, 11:59 pm UTC", URL: "https://ethglobal.com/events", Tags: []string{"Online", "Agents", "Web3"}},
	{ID: "junction-winter", Title: "Junction Europe Sprint", Organizer: "Junction", Location: "Helsinki, Finland", Region: "Europe", DeadlineISO: "2027-01-20T23:59:00+02:00", DeadlineLabel: "Wed, 20 Jan 2027, 11:59 pm EET", URL: "https://hackjunction.com", Tags: []string{"Europe", "DeepTech", "In-person"}},
}

func HackathonStatus(deadlineISO string) (label string, isUrgent, isExpired bool, daysLeft int) {
	t, err := time.Parse(time.RFC3339, deadlineISO)
	if err != nil {
		return "Upcoming", false, false, 99
	}
	diff := time.Until(t)
	if diff <= 0 {
		return "Ended", false, true, 0
	}
	days := int(math.Ceil(diff.Hours() / 24.0))
	if days <= 1 {
		return "Closes today", true, false, 1
	}
	if days <= 7 {
		return fmt.Sprintf("%d days left", days), true, false, days
	}
	return fmt.Sprintf("%d days left", days), false, false, days
}

var HitBranches = []string{"CSE", "IT", "AIML", "ECE", "CHE", "EE", "ME", "CE"}

type DepartmentHub struct {
	Branch      string
	FullName    string
	PortalURL   string
	PortalLabel string
	NotesNote   string
}

var DepartmentHubs = map[string]DepartmentHub{
	"CSE":  {Branch: "CSE", FullName: "Computer Science & Engineering", PortalURL: "https://hitcse.in/2025-26/", PortalLabel: "hitcse.in (Direct PDFs)", NotesNote: "Public Sem 3–8 PYQ PDFs + study materials hosted on hitcse.in."},
	"IT":   {Branch: "IT", FullName: "Information Technology", PortalURL: "https://www.hithaldia.ac.in", PortalLabel: "hithaldia.ac.in · IT Dept", NotesNote: "Core CS/IT subjects share Sem 3–7 bundles with CSE on hitcse.in."},
	"AIML": {Branch: "AIML", FullName: "CSE (AI & Machine Learning)", PortalURL: "https://hitcse.in/2025-26/", PortalLabel: "hitcse.in (Shared CSE/AI)", NotesNote: "Foundational CS papers align with CSE Sem 3–6; paired with AI/ML core tracks."},
	"ECE":  {Branch: "ECE", FullName: "Electronics & Communication Engg.", PortalURL: "https://ecehithaldia.in/", PortalLabel: "ecehithaldia.in", NotesNote: "Syllabus, lab manuals & demo question bank on ecehithaldia.in."},
	"CHE":  {Branch: "CHE", FullName: "Chemical Engineering", PortalURL: "https://hitche.in/study-material/", PortalLabel: "hitche.in/study-material", NotesNote: "Official faculty lecture videos & courseware on hitche.in."},
	"EE":   {Branch: "EE", FullName: "Electrical Engineering", PortalURL: "https://www.hithaldia.ac.in", PortalLabel: "hithaldia.ac.in · EE Dept", NotesNote: "NPTEL Electrical & Control Systems courses + MAKAUT syllabus archive."},
	"ME":   {Branch: "ME", FullName: "Mechanical Engineering", PortalURL: "https://www.hithaldia.ac.in", PortalLabel: "hithaldia.ac.in · ME Dept", NotesNote: "NPTEL Thermodynamics, Fluid & Design courses + MAKAUT syllabus archive."},
	"CE":   {Branch: "CE", FullName: "Civil Engineering", PortalURL: "https://www.hithaldia.ac.in", PortalLabel: "hithaldia.ac.in · CE Dept", NotesNote: "NPTEL Structural & Geotechnical courses + MAKAUT syllabus archive."},
}

type HitPortal struct {
	Title    string
	Subtitle string
	URL      string
}

var HitPortals = []HitPortal{
	{Title: "HIT Official Website & Notices", Subtitle: "Academic notices, circulars, and campus announcements", URL: "https://www.hithaldia.ac.in"},
	{Title: "Aryabhatta Central Library (OPAC)", Subtitle: "75,000+ books, journals, and digital e-resources", URL: "https://www.hithaldia.ac.in"},
	{Title: "NPTEL / SWAYAM Credit Courses", Subtitle: "4 / 8 / 12-week IIT courses for MAKAUT Honours & MAR", URL: "https://onlinecourses.nptel.ac.in"},
	{Title: "MAKAUT Exam & Form Portal", Subtitle: "Exam schedules, admit cards, and semester results", URL: "https://makautexam.net"},
}

type MarActivity struct {
	ID     string
	Label  string
	Points int
	Hint   string
}

var MarActivities = []MarActivity{
	{ID: "moocs-1", Label: "NPTEL / SWAYAM MOOCs Certificate", Points: 20, Hint: "12-week course (also counts toward Honours / MOOCs credits)"},
	{ID: "sih-prayukti", Label: "Hackathon / SIH / HIT Prayukti Tech Fest", Points: 20, Hint: "College or national hackathon participation / finals"},
	{ID: "project-expo", Label: "Technical Project Exhibition / Paper", Points: 20, Hint: "Departmental project showcase or IEEE/conference paper"},
	{ID: "oss-contest", Label: "Open Source PR / Coding Competition", Points: 15, Hint: "GSoC, Hacktoberfest, CodeChef/LeetCode rated contests"},
	{ID: "nss-social", Label: "Blood Donation / NSS / Community Drive", Points: 15, Hint: "Campus NSS camp, blood donation, or rural outreach"},
	{ID: "club-workshop", Label: "HIT Club Workshop (ACM / IEEE / GDG)", Points: 10, Hint: "Attending or organizing hands-on campus workshops"},
}

type PlacementTrack struct {
	Title       string
	Tag         string
	Description string
	Bullets     []string
}

var PlacementTracks = []PlacementTrack{
	{
		Title:       "On-Campus Mass & Core Drives",
		Tag:         "TCS NQT · Infosys · Cognizant · Capgemini",
		Description: "Focus on aptitude speed, CS core (DBMS, OS, OOP), and 1–2 solid full-stack or ML projects.",
		Bullets: []string{
			"Striver A2Z Arrays/Strings/Trees + SQLBolt",
			"Gate Smashers DBMS + OS quick revision",
			"1 deployed project with clean README & live demo",
		},
	},
	{
		Title:       "Off-Campus Product & OSS Track",
		Tag:         "Product Startups · GSoC · LFX · Remote",
		Description: "Target 150+ pattern-based LeetCode problems, system design basics, and merged open-source PRs.",
		Bullets: []string{
			"NeetCode 150 + System Design Primer",
			"2–3 merged PRs in active GitHub repos",
			"Hackathons (SIH, IIT KGP Kshitij, JU Srijan)",
		},
	},
}
