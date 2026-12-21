package db

import "time"

type seedItem struct {
	cat, title, org, email, mode, loc, elig, desc  string
	payType, payDisp, dur, cert, evDate, evTime    string
	applyMode, extURL, direct, status, flag, token string
	views, clicks                                  int
	exp                                            time.Time
	approvedOffset                                 time.Duration
}

func buildSeedItems(now time.Time) []seedItem {
	exp30 := now.Add(30 * 24 * time.Hour)
	exp25 := now.Add(25 * 24 * time.Hour)
	exp20 := now.Add(20 * 24 * time.Hour)
	exp12 := now.Add(12 * 24 * time.Hour)
	exp5 := now.Add(5 * 24 * time.Hour)

	ev := func(dateStr string) time.Time {
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return exp30
		}
		return t.Add(24 * time.Hour)
	}

	items := []seedItem{
		// IDs 1..5 (Core featured items across all 5 categories, newest approved_at on Page 1)
		{
			cat: "skill-development", title: "NASSCOM FutureSkills Prime — AI & Cloud Fluency",
			org: "NASSCOM & MeitY", email: "support@futureskillsprime.in",
			mode: "online", loc: "Remote · India", elig: "Students & youth 18+",
			desc: "Government-backed digital skilling initiative in AI, IoT, Big Data, and Cloud Computing with up to ₹14,500 certification fee reimbursement.",
			payType: "free", payDisp: "Free + Govt Incentive", dur: "Self-paced", cert: "NSQF Aligned Certificate",
			applyMode: "external", extURL: "https://www.futureskillsprime.in",
			status: "live", token: "demo-manage-token-skill-001", views: 412, clicks: 68, exp: exp12,
		},
		{
			cat: "vocational-training", title: "KGTTI Bengaluru — Industrial Automation & Mechatronics",
			org: "Karnataka German Technical Training Institute", email: "info@kgtti.com",
			mode: "in-person", loc: "Dairy Circle · Bengaluru", elig: "ITI / Diploma / 12th Science",
			desc: "Hands-on German-standard training in PLC automation, CNC machining, hydraulics, and robotics at the Bengaluru center.",
			payType: "paid", payDisp: "Govt Subsidized", dur: "6 Months", cert: "KGTTI Dual Certification",
			applyMode: "direct", direct: "WhatsApp: +91 98450 11223 | Walk-in: KGTTI Campus, Dairy Circle, Bengaluru",
			status: "live", token: "demo-manage-token-voc-002", views: 278, clicks: 41, exp: exp25,
		},
		{
			cat: "internships", title: "AICTE National Internship Portal — Bengaluru Roles",
			org: "AICTE / Ministry of Education", email: "outreach@example.org",
			mode: "hybrid", loc: "Bengaluru & Remote", elig: "AICTE / UGC degree & diploma students",
			desc: "Centralized Ministry of Education portal connecting students with verified technical, civic, and corporate internships.",
			payType: "stipend", payDisp: "₹5,000–₹15,000/mo", dur: "2–6 Months", cert: "AICTE Verified Cert",
			applyMode: "quick",
			status: "live", token: "demo-manage-token-int-003", views: 480, clicks: 92, exp: exp5,
		},
		{
			cat: "employment", title: "National Career Service (NCS) — Bengaluru Fresher Jobs",
			org: "Ministry of Labour & Employment", email: "support@ncs.gov.in",
			mode: "in-person", loc: "Bengaluru · Karnataka", elig: "10th / 12th / ITI / Graduates (Freshers)",
			desc: "Official Government of India employment portal featuring verified entry-level private and public sector roles across Bengaluru.",
			payType: "paid", payDisp: "₹14,000–₹28,000/mo", dur: "Full-time",
			applyMode: "external", extURL: "https://www.ncs.gov.in",
			status: "live", token: "demo-manage-token-emp-004", views: 365, clicks: 71, exp: exp25,
		},
		{
			cat: "events", title: "FOSS United Bengaluru — Monthly Open Source Meetup",
			org: "FOSS United Bengaluru", email: "bengaluru@fossunited.org",
			mode: "in-person", loc: "Church Street · Bengaluru", elig: "Open to all students & developers",
			desc: "Community lightning talks on Linux, Go, self-hosting, and contributing to open-source software projects.",
			payType: "free", payDisp: "Free Entry", evDate: "2027-01-09", evTime: "10:30 AM – 1:30 PM",
			applyMode: "external", extURL: "https://fossunited.org",
			status: "live", token: "demo-manage-token-evt-005", views: 285, clicks: 52, exp: ev("2027-01-09"),
		},
		// ID 6: Pending item for Coordinator Moderation Queue
		{
			cat: "skill-development", title: "SWAYAM / NPTEL — Programming in Java & DSA",
			org: "IIT Madras & Ministry of Education", email: "support@nptel.iitm.ac.in",
			mode: "online", loc: "Remote · India", elig: "College students & graduates",
			desc: "Free video lectures and weekly assignments taught by IIT faculty with optional proctored certification exams.",
			payType: "free", payDisp: "Free Audit", dur: "8–12 Weeks", cert: "NPTEL Certificate",
			applyMode: "external", extURL: "https://swayam.gov.in",
			status: "pending", token: "demo-manage-token-pend-006", views: 0, clicks: 0, exp: exp25,
		},

		// --- SKILLS (13 more -> 14 total live) ---
		{
			cat: "skill-development", title: "Infosys Springboard — Python & Web Foundations",
			org: "Infosys Springboard", email: "springboard@infosys.com",
			mode: "online", loc: "Remote · India", elig: "School & college learners",
			desc: "Free self-paced programming courses, coding playgrounds, and virtual proctored exams built with global educators.",
			payType: "free", payDisp: "Free", dur: "Self-paced · 6 Weeks", cert: "Verified Digital Certificate",
			applyMode: "external", extURL: "https://infyspringboard.onwingspan.com", status: "live", token: "tok-sk-02", views: 389, clicks: 54, exp: exp30,
		},
		{
			cat: "skill-development", title: "TCS iON Career Edge — Young Professional",
			org: "TCS iON", email: "tcsion@tcs.com",
			mode: "online", loc: "Remote · India", elig: "Final-year students & freshers",
			desc: "15-day structured course covering communication, resume writing, interview prep, basic accounting, and AI fundamentals.",
			payType: "free", payDisp: "Free", dur: "15 Days · Self-paced", cert: "TCS iON Certificate",
			applyMode: "external", extURL: "https://learning.tcsionhub.in", status: "live", token: "tok-sk-03", views: 355, clicks: 61, exp: exp30,
		},
		{
			cat: "skill-development", title: "Skill India Digital Hub (SIDH) — Digital Literacy",
			org: "NSDC / Ministry of Skill Development", email: "support@skillindiadigital.gov.in",
			mode: "online", loc: "Remote · India", elig: "Youth 15–35",
			desc: "Central Government digital courses in office productivity, AI basics, and workplace readiness across regional languages.",
			payType: "free", payDisp: "Free", dur: "2–4 Weeks", cert: "Skill India Certificate",
			applyMode: "external", extURL: "https://www.skillindiadigital.gov.in", status: "live", token: "tok-sk-04", views: 290, clicks: 45, exp: exp30,
		},
		{
			cat: "skill-development", title: "SWAYAM / NPTEL — Programming, Data Structures & Algorithms",
			org: "IITs & IISc (Ministry of Education)", email: "nptel@iitm.ac.in",
			mode: "online", loc: "Remote · India", elig: "College students & graduates",
			desc: "University-level computer science, Python, and engineering courses free to learn online with optional proctored certification.",
			payType: "free", payDisp: "Free Audit", dur: "8–12 Weeks", cert: "NPTEL Certificate",
			applyMode: "external", extURL: "https://swayam.gov.in", status: "live", token: "tok-sk-05", views: 310, clicks: 40, exp: exp30,
		},
		{
			cat: "skill-development", title: "NIELIT CCC — Course on Computer Concepts",
			org: "NIELIT Bengaluru", email: "ccc@nielit.gov.in",
			mode: "hybrid", loc: "Bengaluru", elig: "10th pass & above",
			desc: "80-hour foundational computer literacy program recognized for state and central government recruitments.",
			payType: "free", payDisp: "Free / Subsidized", dur: "80 Hours", cert: "Govt of India NIELIT Cert",
			applyMode: "external", extURL: "https://student.nielit.gov.in", status: "live", token: "tok-sk-06", views: 245, clicks: 33, exp: exp25,
		},
		{
			cat: "skill-development", title: "Google Cloud Skills Boost — Student Cloud Path",
			org: "Google Cloud Learning", email: "cloudskills@google.com",
			mode: "online", loc: "Remote", elig: "College students",
			desc: "Hands-on cloud labs covering Linux, Kubernetes basics, and Cloud Architecture with shareable skill badges.",
			payType: "free", payDisp: "Free Labs", dur: "Self-paced", cert: "Google Cloud Skill Badges",
			applyMode: "external", extURL: "https://www.cloudskillsboost.google", status: "live", token: "tok-sk-07", views: 270, clicks: 39, exp: exp30,
		},
		{
			cat: "skill-development", title: "Google Skillshop — Analytics, Ads & AI Basics",
			org: "Google Skillshop", email: "skillshop@google.com",
			mode: "online", loc: "Remote", elig: "Students & digital marketers",
			desc: "Free self-paced certifications in Google Analytics, Google Ads, and foundational generative AI tools.",
			payType: "free", payDisp: "Free", dur: "Self-paced", cert: "Google Skillshop Cert",
			applyMode: "external", extURL: "https://skillshop.withgoogle.com", status: "live", token: "tok-sk-08", views: 225, clicks: 31, exp: exp30,
		},
		{
			cat: "skill-development", title: "Microsoft Learn — Azure & AI-900 Fundamentals",
			org: "Microsoft Learn", email: "mslearn@microsoft.com",
			mode: "online", loc: "Remote", elig: "Students & fresh graduates",
			desc: "Free interactive modules preparing learners for cloud computing, cybersecurity, and AI fundamentals.",
			payType: "free", payDisp: "Free Training", dur: "3 Weeks", cert: "Microsoft Learn Trophy",
			applyMode: "external", extURL: "https://learn.microsoft.com", status: "live", token: "tok-sk-09", views: 260, clicks: 35, exp: exp30,
		},
		{
			cat: "skill-development", title: "AWS Educate — Cloud Computing & DevOps Foundations",
			org: "Amazon Web Services", email: "awseducate@amazon.com",
			mode: "online", loc: "Remote", elig: "Students & beginners 16+",
			desc: "Free cloud fundamentals, hands-on AWS console labs, and entry-level DevOps learning pathways.",
			payType: "free", payDisp: "Free", dur: "Self-paced", cert: "AWS Educate Badges",
			applyMode: "external", extURL: "https://aws.amazon.com/education/awseducate/", status: "live", token: "tok-sk-10", views: 240, clicks: 36, exp: exp30,
		},
		{
			cat: "skill-development", title: "Meta Blueprint — Social Media & Digital Marketing",
			org: "Meta", email: "blueprint@meta.com",
			mode: "online", loc: "Remote", elig: "Youth, creators & small businesses",
			desc: "Free courses covering digital marketing strategy, content analytics, and community management.",
			payType: "free", payDisp: "Free Courses", dur: "Self-paced", cert: "Meta Blueprint Badge",
			applyMode: "external", extURL: "https://www.facebook.com/business/learn", status: "live", token: "tok-sk-11", views: 190, clicks: 26, exp: exp30,
		},
		{
			cat: "skill-development", title: "IBM SkillsBuild — Cybersecurity & Data Analytics",
			org: "IBM CSR India", email: "skillsbuild@ibm.com",
			mode: "online", loc: "Remote", elig: "Students & job seekers 18+",
			desc: "Free guided learning tracks in cybersecurity fundamentals, SQL, and workplace communication with digital credentials.",
			payType: "free", payDisp: "Free", dur: "4–6 Weeks", cert: "IBM Digital Credential",
			applyMode: "external", extURL: "https://skillsbuild.org", status: "live", token: "tok-sk-12", views: 230, clicks: 31, exp: exp30,
		},
		{
			cat: "skill-development", title: "Spoken Tutorial — Linux, Python & LibreOffice",
			org: "IIT Bombay Spoken Tutorial", email: "contact@spoken-tutorial.org",
			mode: "online", loc: "Remote · Multilingual", elig: "Open to all students",
			desc: "Audio-video self-learning modules available in English, Kannada, Hindi, and Tamil for practical open-source software skills.",
			payType: "free", payDisp: "Free", dur: "Self-paced", cert: "IIT Bombay Certificate",
			applyMode: "external", extURL: "https://spoken-tutorial.org", status: "live", token: "tok-sk-13", views: 175, clicks: 22, exp: exp30,
		},
		{
			cat: "skill-development", title: "Passport to Earning (P2E) — Financial & Digital Skills",
			org: "YuWaah / UNICEF India", email: "yuwaah@unicef.org",
			mode: "online", loc: "Remote · Mobile-friendly", elig: "Youth aged 14–29",
			desc: "Mobile-first micro-courses on personal finance, digital productivity, and workplace readiness.",
			payType: "free", payDisp: "Free", dur: "2 Weeks", cert: "UNICEF / YuWaah Certificate",
			applyMode: "external", extURL: "https://www.yuwaah.org", status: "live", token: "tok-sk-14", views: 215, clicks: 29, exp: exp30,
		},

		// --- VOCATIONAL (12 more -> 13 total live) ---
		{
			cat: "vocational-training", title: "CMKKY Free Skill Program — Electronics & IT/ITeS",
			org: "Karnataka Skill Development Corp (KSDC)", email: "helpdesk@kaushalkar.karnataka.gov.in",
			mode: "in-person", loc: "Bengaluru Urban & Rural", elig: "Karnataka youth 18–35",
			desc: "Chief Minister's Kaushalya Karnataka Yojane offers free NSQF-aligned short-term vocational courses with placement support.",
			payType: "free", payDisp: "Free (Govt Sponsored)", dur: "2–3 Months", cert: "KSDC NSQF Certificate",
			applyMode: "external", extURL: "https://kaushalkar.karnataka.gov.in", status: "live", token: "tok-tr-02", views: 320, clicks: 52, exp: exp30,
		},
		{
			cat: "vocational-training", title: "PMKVY 4.0 — Short-Term Accredited Trade Certification",
			org: "National Skill Development Corporation (NSDC)", email: "pmkvy@nsdcindia.org",
			mode: "in-person", loc: "Bengaluru Urban & Rural", elig: "10th pass · Youth 18–30",
			desc: "Short-term certified practical courses across IT, electronics, retail, and healthcare via NSDC-accredited centers.",
			payType: "free", payDisp: "Free (PMKVY 4.0)", dur: "3 Months", cert: "NSDC Skill Certificate",
			applyMode: "external", extURL: "https://www.pmkvyofficial.org", status: "live", token: "tok-tr-03", views: 254, clicks: 38, exp: exp25,
		},
		{
			cat: "vocational-training", title: "NSTI Bengaluru — Advanced Diploma in IT & Cloud",
			org: "National Skill Training Institute (DGT)", email: "nsti-blr@dgt.gov.in",
			mode: "in-person", loc: "Yeshwanthpur · Bengaluru", elig: "12th / ITI / Diploma",
			desc: "2-year advanced diploma delivered under DGT with industry-aligned cloud, networking, and full-stack modules.",
			payType: "free", payDisp: "Nominal Govt Fee", dur: "2 Years", cert: "DGT National Diploma",
			applyMode: "external", extURL: "https://nstibengaluru.dgt.gov.in", status: "live", token: "tok-tr-04", views: 295, clicks: 44, exp: exp30,
		},
		{
			cat: "vocational-training", title: "NSTI (Women) Bengaluru — Fashion & Office Trades",
			org: "National Skill Training Institute (Women)", email: "nstiw-blr@dgt.gov.in",
			mode: "in-person", loc: "Hosur Road · Bengaluru", elig: "Women candidates (10th/12th)",
			desc: "Craftsmen and instructor programs in fashion design technology, COPA, and secretarial practice.",
			payType: "free", payDisp: "Nominal Govt Fee", dur: "1 Year", cert: "NCVT Certificate",
			applyMode: "external", extURL: "https://nstiwben.dgt.gov.in", status: "live", token: "tok-tr-05", views: 210, clicks: 28, exp: exp30,
		},
		{
			cat: "vocational-training", title: "Upgraded Govt ITI — Smart Manufacturing & EV",
			org: "Karnataka ITI & Tata Technologies Hub", email: "iti@karnataka.gov.in",
			mode: "in-person", loc: "Peenya · Bengaluru", elig: "10th pass+",
			desc: "Modernized Industry 4.0 ITI labs teaching EV battery service, 3D printing, and CNC precision machining.",
			payType: "free", payDisp: "Govt ITI Fee", dur: "1–2 Years", cert: "NCVT Trade Certificate",
			applyMode: "external", extURL: "https://iti.karnataka.gov.in", status: "live", token: "tok-tr-06", views: 340, clicks: 55, exp: exp30,
		},
		{
			cat: "vocational-training", title: "NTTF Bengaluru — Tool Engineering & Mechatronics",
			org: "Nettur Technical Training Foundation", email: "enquiry@nttftrg.com",
			mode: "in-person", loc: "Peenya & Electronic City · Bengaluru", elig: "10th / 12th pass",
			desc: "Industry-renowned practical diploma in tool & die making, mechatronics, and embedded electronics with placement cell.",
			payType: "paid", payDisp: "Scholarship Available", dur: "3 Years / Short Tracks", cert: "NTTF Technical Diploma",
			applyMode: "external", extURL: "https://www.nttftrg.com", status: "live", token: "tok-tr-07", views: 312, clicks: 49, exp: exp30,
		},
		{
			cat: "vocational-training", title: "Tata STRIVE — Hospitality, Retail & BPO Track",
			org: "Tata STRIVE", email: "info@tatastrive.com",
			mode: "in-person", loc: "Bengaluru", elig: "Youth 18–26 (12th/Grad)",
			desc: "Intensive youth-centric skill program blending domain practice, confidence building, and employer interviews.",
			payType: "free", payDisp: "Free (CSR Funded)", dur: "6–8 Weeks", cert: "Tata STRIVE Certificate",
			applyMode: "external", extURL: "https://www.tatastrive.com", status: "live", token: "tok-tr-08", views: 280, clicks: 43, exp: exp25,
		},
		{
			cat: "vocational-training", title: "Skill India International Centre — Global Trades",
			org: "NSDC International (SIIC Bengaluru)", email: "siic@nsdcindia.org",
			mode: "in-person", loc: "NSTI Campus · Bengaluru", elig: "ITI / Trade experienced youth",
			desc: "Prepares skilled technicians for international employment with language labs and global trade assessments.",
			payType: "free", payDisp: "Govt Supported", dur: "4–8 Weeks", cert: "International Trade Cert",
			applyMode: "external", extURL: "https://www.nsdcindia.org", status: "live", token: "tok-tr-09", views: 225, clicks: 31, exp: exp30,
		},
		{
			cat: "vocational-training", title: "CIPET Bengaluru — Plastics Processing & CAD/CAM",
			org: "CIPET Centre for Skilling", email: "bengaluru@cipet.gov.in",
			mode: "in-person", loc: "Peenya Industrial Area · Bengaluru", elig: "10th / 12th / ITI",
			desc: "Practical machine-operator and CAD/CAM mold design programs for Bengaluru's manufacturing sector.",
			payType: "paid", payDisp: "Govt Subsidized", dur: "6 Months", cert: "CIPET Diploma / Cert",
			applyMode: "external", extURL: "https://www.cipet.gov.in", status: "live", token: "tok-tr-10", views: 170, clicks: 21, exp: exp30,
		},
		{
			cat: "vocational-training", title: "ATDC Bengaluru — Apparel & Merchandising",
			org: "Apparel Training & Design Centre", email: "bengaluru@atdcindia.co.in",
			mode: "in-person", loc: "Bommanahalli · Bengaluru", elig: "8th / 10th / 12th pass",
			desc: "Industry-linked sewing machine operator, quality checker, and apparel production courses near garment hubs.",
			payType: "free", payDisp: "Free / Subsidized", dur: "2–6 Months", cert: "ATDC Sector Cert",
			applyMode: "external", extURL: "https://atdcindia.co.in", status: "live", token: "tok-tr-11", views: 165, clicks: 23, exp: exp25,
		},
		{
			cat: "vocational-training", title: "Don Bosco Tech — HVAC, Electrical & Retail",
			org: "Don Bosco Tech Society", email: "info@dbtech.in",
			mode: "in-person", loc: "Bengaluru", elig: "Youth 18–25",
			desc: "Hands-on AC/refrigeration repair, residential electrical wiring, and retail operations with placement support.",
			payType: "free", payDisp: "Free (NGO Supported)", dur: "3 Months", cert: "DB Tech + NSDC Cert",
			applyMode: "external", extURL: "https://dbtech.in", status: "live", token: "tok-tr-12", views: 205, clicks: 34, exp: exp20,
		},
		{
			cat: "vocational-training", title: "DDUGKY Karnataka — Residential Placement Program",
			org: "DDU-GKY Karnataka", email: "support@ddugky.gov.in",
			mode: "in-person", loc: "Karnataka Residential Centers", elig: "Rural youth 15–35",
			desc: "Free residential skill & trade program with uniform, hostel, food, and post-placement tracking.",
			payType: "free", payDisp: "100% Free Residential", dur: "3–6 Months", cert: "NSDC Certified",
			applyMode: "external", extURL: "https://ddugky.gov.in", status: "live", token: "tok-tr-13", views: 240, clicks: 37, exp: exp30,
		},

		// --- INTERNSHIPS (11 more -> 12 total live) ---
		{
			cat: "internships", title: "NATS Graduate Engineering Apprentice Trainee",
			org: "Board of Apprenticeship Training (SR)", email: "nats@education.gov.in",
			mode: "in-person", loc: "Electronic City · Bengaluru", elig: "B.E./B.Tech & Diploma (2023–2026)",
			desc: "1-year paid government-backed apprenticeship in software, QA, mechanical, and electronics across MNCs.",
			payType: "stipend", payDisp: "₹9,000–₹18,000/mo", dur: "12 Months", cert: "Govt Apprenticeship Cert",
			applyMode: "external", extURL: "https://nats.education.gov.in", status: "live", token: "tok-in-02", views: 420, clicks: 76, exp: exp30,
		},
		{
			cat: "internships", title: "NAPS Industrial & Electronics Apprentice",
			org: "National Apprenticeship Promotion Scheme", email: "naps@apprenticeshipindia.gov.in",
			mode: "in-person", loc: "Hosur Road & Nelamangala", elig: "ITI / 12th / Diploma pass-outs",
			desc: "On-the-job industrial training in electronics assembly, supply chain, and shop-floor quality control.",
			payType: "stipend", payDisp: "₹8,000–₹12,000/mo", dur: "12 Months", cert: "NAPS Contract Cert",
			applyMode: "external", extURL: "https://www.apprenticeshipindia.gov.in", status: "live", token: "tok-in-03", views: 310, clicks: 51, exp: exp30,
		},
		{
			cat: "internships", title: "Volvo Group India — Graduate Apprentice (NATS)",
			org: "Volvo Group India", email: "careers@volvo.com",
			mode: "in-person", loc: "Hoskote / Bagmane · Bengaluru", elig: "Engineering & Diploma freshers",
			desc: "Structured 1-year apprenticeship working alongside manufacturing, quality, and vehicle engineering teams.",
			payType: "stipend", payDisp: "₹15,000+/mo", dur: "12 Months", cert: "Apprenticeship Certificate",
			applyMode: "external", extURL: "https://nats.education.gov.in", status: "live", token: "tok-in-04", views: 365, clicks: 64, exp: exp25,
		},
		{
			cat: "internships", title: "Baxter India — Data & IT Apprentice",
			org: "Baxter Innovations & Business Solutions", email: "india-careers@baxter.com",
			mode: "hybrid", loc: "Whitefield · Bengaluru", elig: "B.E./B.Sc/BCA graduates",
			desc: "1-year NATS apprenticeship supporting healthcare IT operations, reporting, and data pipelines.",
			payType: "stipend", payDisp: "₹14,000/mo", dur: "12 Months", cert: "Corporate Apprentice Cert",
			applyMode: "external", extURL: "https://nats.education.gov.in", status: "live", token: "tok-in-05", views: 295, clicks: 48, exp: exp25,
		},
		{
			cat: "internships", title: "HAL Bengaluru — Student Academic Project Intern",
			org: "Hindustan Aeronautics Limited", email: "hr@hal-india.co.in",
			mode: "in-person", loc: "HAL Campus · Bengaluru", elig: "Pre-final / Final year B.E. students",
			desc: "4–8 week industrial project exposure in avionics, mechanical systems, and aerospace manufacturing.",
			payType: "free", payDisp: "Unpaid (Academic Credit)", dur: "4–8 Weeks", cert: "HAL Project Certificate",
			applyMode: "external", extURL: "https://hal-india.co.in", status: "live", token: "tok-in-06", views: 380, clicks: 62, exp: exp20,
		},
		{
			cat: "internships", title: "ISRO URSC — Student Academic Internship",
			org: "U R Rao Satellite Centre (ISRO)", email: "academic@ursc.gov.in",
			mode: "in-person", loc: "Old Airport Rd · Bengaluru", elig: "B.E./B.Tech/M.Sc (Min 60%)",
			desc: "Research and project internship in satellite subsystems, embedded software, and telemetry analysis.",
			payType: "free", payDisp: "Unpaid (Research Credit)", dur: "6–12 Weeks", cert: "ISRO Project Certificate",
			applyMode: "external", extURL: "https://www.ursc.gov.in", status: "live", token: "tok-in-07", views: 510, clicks: 95, exp: exp25,
		},
		{
			cat: "internships", title: "IISc Bengaluru — Summer Research Fellowship",
			org: "Indian Institute of Science", email: "admissions@iisc.ac.in",
			mode: "in-person", loc: "Malleswaram · Bengaluru", elig: "UG/PG Science & Engineering",
			desc: "Work directly with IISc research labs on computing, materials, or bio-engineering projects.",
			payType: "stipend", payDisp: "₹10,000/mo (Select Labs)", dur: "8 Weeks", cert: "Research Certificate",
			applyMode: "external", extURL: "https://iisc.ac.in", status: "live", token: "tok-in-08", views: 460, clicks: 84, exp: exp25,
		},
		{
			cat: "internships", title: "Bosch India — Embedded & Automotive Intern",
			org: "Robert Bosch Engineering", email: "careers@bosch.in",
			mode: "in-person", loc: "Adugodi · Bengaluru", elig: "ECE / CSE / Mechanical students",
			desc: "Hands-on internship in embedded C, sensor testing, and automotive software verification.",
			payType: "stipend", payDisp: "₹15,000–₹20,000/mo", dur: "6 Months", cert: "Internship Certificate",
			applyMode: "external", extURL: "https://www.bosch.in/careers", status: "live", token: "tok-in-09", views: 390, clicks: 71, exp: exp25,
		},
		{
			cat: "internships", title: "Flipkart — Supply Chain & Engineering Internships",
			org: "Flipkart", email: "campus@flipkart.com",
			mode: "in-person", loc: "Bellandur & Soukya Rd · Bengaluru", elig: "Graduates & final-year students",
			desc: "Student and graduate roles across logistics planning, warehouse operations, and software engineering.",
			payType: "stipend", payDisp: "Paid Stipend", dur: "3–6 Months", cert: "Completion Certificate",
			applyMode: "external", extURL: "https://www.flipkartcareers.com", status: "live", token: "tok-in-10", views: 250, clicks: 42, exp: exp20,
		},
		{
			cat: "internships", title: "Amazon India — Student Programs & Internships",
			org: "Amazon India", email: "student-programs@amazon.com",
			mode: "hybrid", loc: "Bengaluru · Karnataka", elig: "Enrolled B.E./B.Tech/MBA students",
			desc: "Official Amazon student internships in SDE, operations, data analysis, and support engineering.",
			payType: "stipend", payDisp: "Competitive Stipend", dur: "2–6 Months", cert: "Amazon Internship",
			applyMode: "external", extURL: "https://www.amazon.jobs", status: "live", token: "tok-in-11", views: 340, clicks: 59, exp: exp25,
		},
		{
			cat: "internships", title: "Swiggy — Campus & Analytics Internships",
			org: "Swiggy", email: "careers@swiggy.in",
			mode: "hybrid", loc: "Embassy TechVillage · Bengaluru", elig: "Final-year students & freshers",
			desc: "Entry-level internships in operations analytics, category support, and backend/frontend engineering.",
			payType: "stipend", payDisp: "Paid Stipend", dur: "3–6 Months", cert: "Internship Certificate",
			applyMode: "external", extURL: "https://careers.swiggy.com", status: "live", token: "tok-in-12", views: 280, clicks: 46, exp: exp25,
		},

		// --- JOBS (10 more -> 11 total live) ---
		{
			cat: "employment", title: "TCS NextStep — Ninja, Digital & Prime Freshers",
			org: "Tata Consultancy Services (TCS)", email: "careers@tcs.com",
			mode: "in-person", loc: "Bengaluru · India", elig: "B.E./B.Tech/MCA/M.Sc/B.Sc Freshers",
			desc: "National Qualifier Test (TCS NQT) hiring pathway for entry-level software engineering and IT operations roles.",
			payType: "paid", payDisp: "₹3.36–₹9 LPA", dur: "Full-time",
			applyMode: "external", extURL: "https://nextstep.tcs.com", status: "live", token: "tok-jb-02", views: 440, clicks: 82, exp: exp30,
		},
		{
			cat: "employment", title: "Infosys Careers — Systems Engineer & Operations Exec",
			org: "Infosys", email: "talent@infosys.com",
			mode: "in-person", loc: "Electronic City · Bengaluru", elig: "Freshers (B.E./B.Tech/BCA/B.Sc)",
			desc: "Off-campus and campus fresher hiring for Systems Engineer and Operations Executive roles in Bengaluru.",
			payType: "paid", payDisp: "₹3.6+ LPA", dur: "Full-time",
			applyMode: "external", extURL: "https://www.infosys.com/careers", status: "live", token: "tok-jb-03", views: 410, clicks: 75, exp: exp30,
		},
		{
			cat: "employment", title: "Wipro Careers — WILP & NLTH Fresher Hiring",
			org: "Wipro", email: "campus@wipro.com",
			mode: "in-person", loc: "Sarjapur / Electronic City · Bengaluru", elig: "B.Sc/BCA & Engineering Freshers",
			desc: "Work Integrated Learning Programme (WILP) and National Level Talent Hunt for fresh graduates.",
			payType: "paid", payDisp: "₹15,488/mo+ (WILP)", dur: "Full-time",
			applyMode: "external", extURL: "https://careers.wipro.com", status: "live", token: "tok-jb-04", views: 375, clicks: 68, exp: exp30,
		},
		{
			cat: "employment", title: "Accenture India — Associate Software & Analyst",
			org: "Accenture", email: "india.careers@accenture.com",
			mode: "hybrid", loc: "Bengaluru Campuses", elig: "0–1 Year Experience / Freshers",
			desc: "Entry-level Associate Software Engineer and Operations Analyst openings across Accenture Bengaluru.",
			payType: "paid", payDisp: "₹4.5+ LPA", dur: "Full-time",
			applyMode: "external", extURL: "https://www.accenture.com/in-en/careers", status: "live", token: "tok-jb-05", views: 390, clicks: 72, exp: exp30,
		},
		{
			cat: "employment", title: "Amazon Jobs India — Bengaluru Entry-Level & Ops",
			org: "Amazon India", email: "jobs@amazon.in",
			mode: "in-person", loc: "Bengaluru · Karnataka", elig: "12th pass / Graduates (0–1 yr)",
			desc: "Entry-level openings in customer support, fulfillment operations, data analysis, and SDE-1.",
			payType: "paid", payDisp: "Competitive Salary", dur: "Full-time",
			applyMode: "external", extURL: "https://www.amazon.jobs", status: "live", token: "tok-jb-06", views: 350, clicks: 64, exp: exp30,
		},
		{
			cat: "employment", title: "Flipkart Careers — Bengaluru Graduate & Ops Roles",
			org: "Flipkart", email: "jobs@flipkart.com",
			mode: "in-person", loc: "Bengaluru · Karnataka", elig: "Freshers & Graduates",
			desc: "Graduate trainee, supply chain operations, and entry-level engineering positions in Bengaluru.",
			payType: "paid", payDisp: "Competitive Salary", dur: "Full-time",
			applyMode: "external", extURL: "https://www.flipkartcareers.com", status: "live", token: "tok-jb-07", views: 315, clicks: 56, exp: exp30,
		},
		{
			cat: "employment", title: "Swiggy Careers — Bengaluru Operations & Tech Support",
			org: "Swiggy", email: "jobs@swiggy.in",
			mode: "hybrid", loc: "Bengaluru · Karnataka", elig: "Graduates & Freshers",
			desc: "Entry-level roles in city operations, merchant onboarding, customer delight, and tech support.",
			payType: "paid", payDisp: "Competitive Salary", dur: "Full-time",
			applyMode: "external", extURL: "https://careers.swiggy.com", status: "live", token: "tok-jb-08", views: 270, clicks: 49, exp: exp30,
		},
		{
			cat: "employment", title: "Zomato Careers — Operations & Support Roles",
			org: "Zomato", email: "careers@zomato.com",
			mode: "in-person", loc: "Bengaluru · Karnataka", elig: "Graduates & Freshers",
			desc: "Full-time entry-level roles in catalog operations, partner support, and hyperlocal logistics.",
			payType: "paid", payDisp: "Competitive Salary", dur: "Full-time",
			applyMode: "external", extURL: "https://www.zomato.com/careers", status: "live", token: "tok-jb-09", views: 245, clicks: 41, exp: exp30,
		},
		{
			cat: "employment", title: "Skill India Digital — Job Exchange & Rozgar Melas",
			org: "NSDC / MSDE", email: "jobs@skillindiadigital.gov.in",
			mode: "in-person", loc: "Bengaluru & Karnataka", elig: "Skilled youth, ITI & Graduates",
			desc: "Verified local and national job openings matched to NSQF certifications and Rozgar Mela hiring drives.",
			payType: "paid", payDisp: "Industry Standard", dur: "Full-time",
			applyMode: "external", extURL: "https://www.skillindiadigital.gov.in", status: "live", token: "tok-jb-10", views: 280, clicks: 50, exp: exp30,
		},
		{
			cat: "employment", title: "Kaushalya Karnataka — State Employment Exchange",
			org: "Dept. of SDEL, Govt. of Karnataka", email: "jobs@kaushalkar.karnataka.gov.in",
			mode: "in-person", loc: "Bengaluru & Karnataka", elig: "Karnataka youth (10th–Graduates)",
			desc: "State-verified local MSME and industrial job listings connected with KSDC district employment cells.",
			payType: "paid", payDisp: "State Wage / Standard", dur: "Full-time",
			applyMode: "external", extURL: "https://kaushalkar.karnataka.gov.in", status: "live", token: "tok-jb-11", views: 260, clicks: 47, exp: exp30,
		},

		// --- EVENTS (11 more -> 12 total live) ---
		{
			cat: "events", title: "AI India Expo 2027",
			org: "AI India Organizers", email: "info@aiindiaexpo.com",
			mode: "in-person", loc: "Bengaluru", elig: "Students, developers & researchers",
			desc: "Three-day showcase of applied artificial intelligence, enterprise tools, and student innovation booths.",
			payType: "free", payDisp: "Student Pass Available", evDate: "2027-01-11", evTime: "9:30 AM – 6:00 PM",
			applyMode: "external", extURL: "https://www.aiindiaexpo.com", status: "live", token: "tok-ev-02", views: 310, clicks: 54, exp: ev("2027-01-13"),
		},
		{
			cat: "events", title: "Grace Hopper Celebration India (GHCI 27)",
			org: "AnitaB.org India", email: "ghci@anitab.org",
			mode: "in-person", loc: "Bengaluru", elig: "Women in computing & students",
			desc: "India's premier tech gathering for women in computing featuring career fairs, mentoring circles, and tech talks.",
			payType: "paid", payDisp: "Scholarship / Pass", evDate: "2027-01-20", evTime: "9:00 AM – 5:30 PM",
			applyMode: "external", extURL: "https://ghcindia.anitab.org", status: "live", token: "tok-ev-03", views: 440, clicks: 88, exp: ev("2027-01-22"),
		},
		{
			cat: "events", title: "The Fifth Elephant Winter Edition",
			org: "Hasgeek Community", email: "info@hasgeek.com",
			mode: "in-person", loc: "NIMHANS Convention Centre · Bengaluru", elig: "Data engineers & CS students",
			desc: "Deep-dive data engineering, ML systems, and architecture conference with hands-on technical workshops.",
			payType: "paid", payDisp: "Student Ticket", evDate: "2027-01-22", evTime: "9:30 AM – 5:30 PM",
			applyMode: "external", extURL: "https://hasgeek.com", status: "live", token: "tok-ev-04", views: 265, clicks: 41, exp: ev("2027-01-23"),
		},
		{
			cat: "events", title: "Atlassian Team for Builders: Bengaluru",
			org: "Atlassian Developer Relations", email: "events@atlassian.com",
			mode: "in-person", loc: "Bengaluru", elig: "Developers & engineering students",
			desc: "Collaborative engineering sessions, developer productivity workshops, and live builder showcases.",
			payType: "free", payDisp: "Free RSVP", evDate: "2027-02-25", evTime: "10:00 AM – 5:00 PM",
			applyMode: "external", extURL: "https://www.atlassian.com", status: "live", token: "tok-ev-05", views: 290, clicks: 49, exp: ev("2027-02-27"),
		},
		{
			cat: "events", title: "Machine Learning Developers Summit (MLDS 2027)",
			org: "AIM Research", email: "events@analyticsindiamag.com",
			mode: "in-person", loc: "NIMHANS Convention Centre · Bengaluru", elig: "ML students & practitioners",
			desc: "Two-day applied machine learning conference covering LLMs, computer vision, and production deployment.",
			payType: "paid", payDisp: "Student Pass", evDate: "2027-03-16", evTime: "9:00 AM – 6:00 PM",
			applyMode: "external", extURL: "https://mlds.analyticsindiamag.com", status: "live", token: "tok-ev-06", views: 275, clicks: 44, exp: ev("2027-03-17"),
		},
		{
			cat: "events", title: "PMNAM — Bengaluru National Apprenticeship Mela",
			org: "MSDE & Karnataka DGT", email: "pmnam@apprenticeshipindia.gov.in",
			mode: "in-person", loc: "Govt ITI Campus · Bengaluru", elig: "ITI, Diploma & 10th/12th pass",
			desc: "Spot interviews with local industries for paid NAPS and NATS apprenticeship contracts. Bring Aadhaar & marksheets.",
			payType: "free", payDisp: "Free Walk-in", evDate: "2027-01-13", evTime: "9:30 AM – 4:00 PM",
			applyMode: "external", extURL: "https://www.apprenticeshipindia.gov.in", status: "live", token: "tok-ev-07", views: 360, clicks: 72, exp: ev("2027-01-13"),
		},
		{
			cat: "events", title: "KSDC Udyoga Mela — Karnataka Youth Job Fair",
			org: "Karnataka Skill Development Corp", email: "udyoga@kaushalkar.karnataka.gov.in",
			mode: "in-person", loc: "Bengaluru Urban", elig: "10th, 12th, ITI, Diploma & Graduates",
			desc: "Multi-sector job fair connecting trained youth and freshers with local MSMEs and corporate recruiters.",
			payType: "free", payDisp: "Free Entry", evDate: "2027-01-25", evTime: "10:00 AM – 4:00 PM",
			applyMode: "external", extURL: "https://kaushalkar.karnataka.gov.in", status: "live", token: "tok-ev-08", views: 395, clicks: 81, exp: ev("2027-01-25"),
		},
		{
			cat: "events", title: "HackerX Bengaluru — Developer Hiring Mixer",
			org: "HackerX", email: "hello@hackerx.org",
			mode: "in-person", loc: "Indiranagar · Bengaluru", elig: "Final-year devs & junior engineers",
			desc: "Speed-networking hiring fair where candidates meet 10–15 hiring engineering teams face-to-face.",
			payType: "free", payDisp: "Free (Invite/RSVP)", evDate: "2027-02-04", evTime: "6:30 PM – 9:00 PM",
			applyMode: "external", extURL: "https://hackerx.org", status: "live", token: "tok-ev-09", views: 250, clicks: 43, exp: ev("2027-02-04"),
		},
		{
			cat: "events", title: "WomenHack Bengaluru — Tech Career Fair",
			org: "WomenHack", email: "hello@womenhack.com",
			mode: "in-person", loc: "MG Road · Bengaluru", elig: "Women in tech (Interns & Full-time)",
			desc: "Inclusive career mixer connecting female engineering students and developers with hiring tech teams.",
			payType: "free", payDisp: "Free RSVP", evDate: "2027-02-11", evTime: "6:00 PM – 8:30 PM",
			applyMode: "external", extURL: "https://womenhack.com", status: "live", token: "tok-ev-10", views: 230, clicks: 39, exp: ev("2027-02-11"),
		},
		{
			cat: "events", title: "Unstop & Devfolio — Bengaluru Student Hackathons",
			org: "Unstop / Devfolio Community", email: "support@unstop.com",
			mode: "hybrid", loc: "Bengaluru Campuses", elig: "College teams (2–4 members)",
			desc: "Rolling open-innovation hackathons on AI, fintech, and civic-tech hosted across Bengaluru colleges and hubs.",
			payType: "free", payDisp: "Free Registration", evDate: "2027-01-30", evTime: "10:00 AM – 6:00 PM",
			applyMode: "external", extURL: "https://unstop.com", status: "live", token: "tok-ev-11", views: 315, clicks: 58, exp: ev("2027-01-31"),
		},
		{
			cat: "events", title: "Techsnap Bengaluru — Developer Workshops & Bootcamps",
			org: "Techsnap Community", email: "hello@techsnap.in",
			mode: "in-person", loc: "Koramangala · Bengaluru", elig: "Beginners & CS students",
			desc: "Curated weekend workshops, coding bootcamps, and builder meetups across Bengaluru.",
			payType: "free", payDisp: "Free / Low Cost", evDate: "2027-01-17", evTime: "11:00 AM – 3:00 PM",
			applyMode: "external", extURL: "https://techsnap.in", status: "live", token: "tok-ev-12", views: 220, clicks: 37, exp: ev("2027-01-17"),
		},
	}

	for i := range items {
		if i < 5 {
			items[i].approvedOffset = 0
		} else {
			items[i].approvedOffset = time.Duration(i) * time.Hour
		}
	}
	return items
}
