import { createContext, useContext, useEffect, useReducer, type ReactNode } from "react";

// ThemeContext: stores 'light' | 'dark', persists to localStorage, and writes
// data-theme on <html> so the SCSS variables in _variables.scss flip on toggle.

export type Theme = "light" | "dark";

interface ThemeState { theme: Theme; }
type ThemeAction = { type: "SET"; theme: Theme } | { type: "TOGGLE" };

const STORAGE_KEY = "travelohi.theme";

const initialState = (): ThemeState => {
  const stored = (typeof window !== "undefined" && window.localStorage.getItem(STORAGE_KEY)) as Theme | null;
  return { theme: stored === "dark" || stored === "light" ? stored : "light" };
};

const reducer = (state: ThemeState, action: ThemeAction): ThemeState => {
  switch (action.type) {
    case "SET":    return { theme: action.theme };
    case "TOGGLE": return { theme: state.theme === "light" ? "dark" : "light" };
  }
};

interface ThemeContextValue {
  theme: Theme;
  toggle: () => void;
  setTheme: (t: Theme) => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [state, dispatch] = useReducer(reducer, undefined, initialState);

  useEffect(() => {
    document.documentElement.setAttribute("data-theme", state.theme);
    try { window.localStorage.setItem(STORAGE_KEY, state.theme); } catch {}
  }, [state.theme]);

  return (
    <ThemeContext.Provider
      value={{
        theme: state.theme,
        toggle: () => dispatch({ type: "TOGGLE" }),
        setTheme: (t) => dispatch({ type: "SET", theme: t }),
      }}
    >
      {children}
    </ThemeContext.Provider>
  );
}

export function useTheme(): ThemeContextValue {
  const ctx = useContext(ThemeContext);
  if (!ctx) throw new Error("useTheme must be used inside <ThemeProvider>");
  return ctx;
}
