import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { ContentLanguageProvider, getActiveContentLanguage, setActiveContentLanguage, useContentLanguage } from "./content-language";
import { localizedPartFocus, localizedSectorCopy, localizedTeachingKindLabel } from "./content-i18n";

function LanguageHarness() {
  const { lang, setLang } = useContentLanguage();
  return (
    <div>
      <span data-testid="active-lang">{lang}</span>
      <span data-testid="part-focus">{localizedPartFocus(5, "Incomplete sentences", lang)}</span>
      <span data-testid="teaching-label">{localizedTeachingKindLabel("tips_tricks", lang)}</span>
      <span data-testid="sector-heading">{localizedSectorCopy(5, lang).studyGuidesHeading}</span>
      <button type="button" onClick={() => setLang("vi")}>Switch VI</button>
      <button type="button" onClick={() => setLang("en")}>Switch EN</button>
    </div>
  );
}

describe("ContentLanguageProvider", () => {
  afterEach(() => {
    cleanup();
    window.localStorage.clear();
    setActiveContentLanguage(null);
  });

  it("defaults to en, switches to vi, and persists to localStorage", () => {
    render(
      <ContentLanguageProvider>
        <LanguageHarness />
      </ContentLanguageProvider>,
    );
    expect(screen.getByTestId("active-lang").textContent).toBe("en");
    expect(screen.getByTestId("teaching-label").textContent).toBe("TOEIC Tips & Tricks");
    expect(getActiveContentLanguage()).toBe("en");

    fireEvent.click(screen.getByRole("button", { name: "Switch VI" }));
    expect(screen.getByTestId("active-lang").textContent).toBe("vi");
    expect(screen.getByTestId("teaching-label").textContent).toBe("Mẹo làm bài TOEIC");
    expect(screen.getByTestId("part-focus").textContent).toContain("Hoàn thành câu");
    expect(screen.getByTestId("sector-heading").textContent).toContain("Tài liệu giảng dạy");
    expect(window.localStorage.getItem("littlebird:content-lang")).toBe("vi");
    expect(getActiveContentLanguage()).toBe("vi");
  });

  it("restores saved vi preference from localStorage on mount", () => {
    window.localStorage.setItem("littlebird:content-lang", "vi");
    render(
      <ContentLanguageProvider>
        <LanguageHarness />
      </ContentLanguageProvider>,
    );
    expect(screen.getByTestId("active-lang").textContent).toBe("vi");
    expect(getActiveContentLanguage()).toBe("vi");
  });
});
