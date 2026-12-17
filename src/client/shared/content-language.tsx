import { createContext, useContext, useEffect, useState, type ReactNode } from "react";

export type ContentLanguage = "en" | "vi";

const STORAGE_KEY = "littlebird:content-lang";

// Module-level active language read by api.ts so learner requests carry X-Content-Lang
// only when the provider (or explicit setter) is active, keeping standalone API unit tests untouched.
let activeLanguage: ContentLanguage | null = null;

export function getActiveContentLanguage(): ContentLanguage | null {
  return activeLanguage;
}

export function setActiveContentLanguage(lang: ContentLanguage | null) {
  activeLanguage = lang;
}

export function readStoredContentLanguage(): ContentLanguage {
  if (typeof window === "undefined") return "en";
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    return raw === "vi" ? "vi" : "en";
  } catch {
    return "en";
  }
}

export function writeStoredContentLanguage(lang: ContentLanguage) {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(STORAGE_KEY, lang);
  } catch {
    // Ignore storage quota / privacy errors.
  }
}

interface ContentLanguageContextValue {
  lang: ContentLanguage;
  setLang: (lang: ContentLanguage) => void;
}

const ContentLanguageContext = createContext<ContentLanguageContextValue>({
  lang: "en",
  setLang: () => {},
});

export function ContentLanguageProvider({ children }: { children: ReactNode }) {
  const [lang, setLangState] = useState<ContentLanguage>(() => {
    const initial = readStoredContentLanguage();
    activeLanguage = initial;
    return initial;
  });

  useEffect(() => {
    activeLanguage = lang;
    return () => {
      activeLanguage = null;
    };
  }, [lang]);

  function setLang(next: ContentLanguage) {
    activeLanguage = next;
    writeStoredContentLanguage(next);
    setLangState(next);
  }

  return (
    <ContentLanguageContext.Provider value={{ lang, setLang }}>
      {children}
    </ContentLanguageContext.Provider>
  );
}

export function useContentLanguage(): ContentLanguageContextValue {
  return useContext(ContentLanguageContext);
}
