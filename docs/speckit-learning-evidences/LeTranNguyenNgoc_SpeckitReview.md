# Training Completion Report: Spec-Driven Development (SDD)

Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

![Lê Trần Nguyên Ngọc — Spec Kit learning completion evidence](../images/speckit-learning-evidences/LeTranNguyenNgoc_SpeckitCerti.png)

**Date Completed:** November 7, 2026.
**Training Module:** [Spec-driven development with GitHub Spec Kit for enterprise developers](https://learn.microsoft.com/en-us/training/modules/spec-driven-development-github-spec-kit-enterprise-developers/).
**Team Name:** Little Bird.
**Team Members:**

1. Nguyễn Diệp Thân.
2. Sử Trường Giang.
3. Lê Trần Nguyên Ngọc.
4. Huỳnh Thanh Phúc.
5. Tạ Đức Dũng.

---

## 1. Evidence of Completion

Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

The following Microsoft Learn profile and badge evidence records completion of the module:

- **Nguyễn Diệp Thân:**
  ![Nguyễn Diệp Thân — Spec Kit learning completion evidence](../images/speckit-learning-evidences/NguyenDiepThan_SpeckitCerti.png)
- **Sử Trường Giang:**
  ![Sử Trường Giang — Spec Kit learning completion evidence](../images/speckit-learning-evidences/SuTruongGiang_SpeckitCerti.png)
- **Lê Trần Nguyên Ngọc:**
  [Microsoft Learn achievement](https://learn.microsoft.com/api/achievements/share/en-us/NgocLe-9013/4C46N7DK?sharingId=C403F80E525BC323).
- **Huỳnh Thanh Phúc:**
  ![Huỳnh Thanh Phúc — Spec Kit learning completion evidence](../images/speckit-learning-evidences/HuynhThanhPhuc_SpeckitCerti.png)
- **Tạ Đức Dũng:**
  ![Tạ Đức Dũng — Spec Kit learning completion evidence](../images/speckit-learning-evidences/TaDucDung_SpeckitCerti.png)

---

## 2. Training Summary: What We Learned

Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

Through this module, our team explored how to use **Spec-Driven Development (SDD)** alongside AI coding assistants such as GitHub Copilot to build software more consistently and effectively.

**Key Takeaways and Concepts Learned:**

- **The Core Problem Solved:** We learned that context fragmentation is a major issue when chatting with AI. SDD addresses this through persistent Markdown files as the “single source of truth” rather than relying on temporary chat histories.
- **GitHub Spec Kit Workflow:** We understood the standardized workflow using the Specify CLI (`specify init`) and reusable slash commands such as `/speckit.plan`.
- **Understanding SDD Artifacts:** We learned the distinct roles of the four core Markdown files:
  - `constitution.md`: The project's guardrails, defining technology standards, coding conventions, and security requirements.
  - `spec.md`: Defines **what** to build based on user requirements and acceptance criteria.
  - `plan.md`: Defines **how** to build it, detailing the technical architecture and approach.
  - `tasks.md`: Breaks down the high-level plan into specific, actionable phases and milestones for implementation.
- **Team Collaboration:** We learned why these artifacts belong in version control (Git) so all members can access them, and how automated specification validation in CI/CD pipelines helps keep code aligned with requirements.
