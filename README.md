# Virtual World English Learning Platform - Little Bird

> **Course:** Introduction to Software Engineering (Intro SE)  

---

## Team Members

| No. | Full Name | Student ID | Primary Role | GitHub Username |
| :---: | :--- | :---: | :--- | :--- |
| 1 | Sử Trường Giang | 24127005 | DevOps / Tester / Quality lead | @shelterin2006 |
| 2 | Lê Trần Nguyên Ngọc | 24127090 | Proposal / Documentation lead | @Lengoc06 |
| 3 | Huỳnh Thanh Phúc | 24127105 | Technical lead | @fazeisfaze |
| 4 | Nguyễn Diệp Thân | 24127120 | Leader / Scrum Master | @THANForeigner |
| 5 | Tạ Đức Dũng | 24127171 | Survey lead / UI, UX lead | @dungta1610 |

---

## Project Guidelines & Team Documents

All team members must adhere to our standardized workflows and agreements:
- [Contributing Guidelines & Git Workflow](CONTRIBUTING.md)
- [Team Contract & Working Agreement](docs/management/markdown/Team_Contract.md)
- [Pull Request Template](.github/PULL_REQUEST_TEMPLATE.md)
- [Development Tools and Process Setup](docs/management/markdown/Development_Tools_and_Process_Setup.md)

---

## 4. Repository and Folder Structure

In strict compliance with the **Group Formation Contract (Section 5)**:

```text
├── .github/
│   ├── workflows/             # Automated CI/CD workflows
│   └── PULL_REQUEST_TEMPLATE.md # Pull request template
├── docs/                      # Project documentation
│   ├── management/            # Team contract, weekly plans, meeting minutes
│   ├── requirements/          # Requirements specification (SRS, Use cases)
│   ├── analysis-and-design/   # Architecture design, ERD, Class diagrams
│   └── test/                  # Test plan, Test cases, Test report
├── src/                       # Application source code
├── .env.example               # Environment variables template (contains no secrets)
├── .gitignore                 # List of files ignored by Git
├── CONTRIBUTING.md            # Team conventions & Git workflow
└── README.md                  # Project overview and documentation
```

## Getting Started

### Local Setup
1. Clone the repository:
   ```bash
   git clone https://github.com/shelterin2006/IntroSE-LittleBird.git
   cd IntroSE-LittleBird
   ```
2. Set up local configuration (secrets must never be committed):
   ```bash
   cp .env.example .env
   ```
3. Run the static preview:
   ```bash
   python3 -m http.server 8080
   ```
   Open `http://localhost:8080` in your browser.

## Governance & Documentation

- [Team Contract](docs/management/markdown/Team_Contract.md) – Working principles, sprint cadence, DoD, decision making, and grading criteria.
- [Contributing Guidelines](CONTRIBUTING.md) – GitHub Flow, Conventional Commits, coding conventions, and review procedures.
- [Pull Request Template](.github/PULL_REQUEST_TEMPLATE.md) – PR checklist and DoD verification.
- [Development Tools and Process Setup](docs/management/markdown/Development_Tools_and_Process_Setup.md) – Communication, Jira setup, CI/CD, and VPS infrastructure.