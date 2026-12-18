import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App";
import {
  DENSITY_STORAGE_KEY,
  THEME_STORAGE_KEY,
} from "./lib/theme/constants";
import { parseRoute } from "./lib/theme/useRoute";

const OVERVIEW_HEADING = /overview/i;
const PIPELINE_HEADING = /pipeline/i;

function clearThemeStorage() {
  window.localStorage.removeItem(THEME_STORAGE_KEY);
  window.localStorage.removeItem(DENSITY_STORAGE_KEY);
}

function resetDocumentAttrs() {
  document.documentElement.removeAttribute("data-mode");
  document.documentElement.removeAttribute("data-density");
}

describe("theme", () => {
  beforeEach(() => {
    clearThemeStorage();
    resetDocumentAttrs();
    window.location.hash = "#/overview";
  });

  afterEach(() => {
    clearThemeStorage();
    resetDocumentAttrs();
  });

  it("persists mode and density in localStorage and restores on load", async () => {
    const user = userEvent.setup();
    render(<App />);
    const darkButton = screen.getAllByRole("button", { name: /^dark$/i })[0]!;
    await user.click(darkButton);
    await waitFor(() => {
      expect(window.localStorage.getItem(THEME_STORAGE_KEY)).toBe("dark");
    });
    const compactButton = screen.getAllByRole("button", {
      name: /^compact$/i,
    })[0]!;
    await user.click(compactButton);
    await waitFor(() => {
      expect(window.localStorage.getItem(DENSITY_STORAGE_KEY)).toBe("compact");
    });

    cleanup();
    clearThemeStorage();
    document.documentElement.removeAttribute("data-mode");
    document.documentElement.removeAttribute("data-density");
    window.localStorage.setItem(THEME_STORAGE_KEY, "dark");
    window.localStorage.setItem(DENSITY_STORAGE_KEY, "compact");

    render(<App />);
    expect(document.documentElement.getAttribute("data-mode")).toBe("dark");
    expect(document.documentElement.getAttribute("data-density")).toBe(
      "compact",
    );
  });

  it("auto mode follows a mocked prefers-color-scheme change", async () => {
    let matches = false;
    const listeners = new Set<(e: MediaQueryListEvent) => void>();
    const mql = {
      get matches() {
        return matches;
      },
      media: "(prefers-color-scheme: dark)",
      addEventListener: (
        _type: string,
        fn: (e: MediaQueryListEvent) => void,
      ) => {
        listeners.add(fn);
      },
      removeEventListener: (
        _type: string,
        fn: (e: MediaQueryListEvent) => void,
      ) => {
        listeners.delete(fn);
      },
      addListener: (fn: (e: MediaQueryListEvent) => void) => {
        listeners.add(fn);
      },
      removeListener: (fn: (e: MediaQueryListEvent) => void) => {
        listeners.delete(fn);
      },
      onchange: null as ((e: MediaQueryListEvent) => void) | null,
      dispatchEvent: () => true,
    };
    vi.spyOn(window, "matchMedia").mockImplementation(() => mql as MediaQueryList);

    window.localStorage.setItem(THEME_STORAGE_KEY, "auto");
    render(<App />);
    expect(document.documentElement.getAttribute("data-mode")).toBe("auto");

    matches = true;
    for (const fn of listeners) {
      fn({ matches: true } as MediaQueryListEvent);
    }
    await waitFor(() => {
      expect(document.documentElement.getAttribute("data-color-scheme")).toBe(
        "dark",
      );
    });

    vi.restoreAllMocks();
  });

  it("ignores invalid stored theme and density values", () => {
    window.localStorage.setItem(THEME_STORAGE_KEY, "neon");
    window.localStorage.setItem(DENSITY_STORAGE_KEY, "wide");
    render(<App />);
    expect(document.documentElement.getAttribute("data-mode")).toBe("auto");
    expect(document.documentElement.getAttribute("data-density")).toBe(
      "comfortable",
    );
  });

  it("density toggles data-density on html", async () => {
    const user = userEvent.setup();
    render(<App />);
    expect(document.documentElement.getAttribute("data-density")).toBe(
      "comfortable",
    );
    const compactButton = screen.getAllByRole("button", {
      name: /^compact$/i,
    })[0]!;
    await user.click(compactButton);
    await waitFor(() => {
      expect(document.documentElement.getAttribute("data-density")).toBe(
        "compact",
      );
    });
  });
});

describe("routing", () => {
  beforeEach(() => {
    clearThemeStorage();
    resetDocumentAttrs();
  });

  it("parseRoute resolves overview and pipeline hashes", () => {
    expect(parseRoute("#/overview")).toBe("overview");
    expect(parseRoute("#/pipeline")).toBe("pipeline");
    expect(parseRoute("")).toBe("overview");
    expect(parseRoute("#/unknown")).toBe("overview");
  });

  it("shows pipeline placeholder when hash is pipeline", () => {
    window.location.hash = "#/pipeline";
    render(<App />);
    const main = screen.getByRole("main");
    expect(
      within(main).getByRole("heading", { name: PIPELINE_HEADING }),
    ).toBeVisible();
  });

  it("falls back to overview for unknown hash", () => {
    window.location.hash = "#/nope";
    render(<App />);
    const main = screen.getByRole("main");
    expect(
      within(main).getByRole("heading", { name: OVERVIEW_HEADING }),
    ).toBeVisible();
  });
});

describe("command palette", () => {
  beforeEach(() => {
    clearThemeStorage();
    resetDocumentAttrs();
    window.location.hash = "#/overview";
  });

  it("opens with Ctrl+K, closes with Escape and returns focus to trigger", async () => {
    const user = userEvent.setup();
    render(<App />);
    const trigger = screen.getByRole("button", { name: /command palette/i });
    trigger.focus();
    await user.keyboard("{Control>}k{/Control}");
    expect(screen.getByRole("dialog")).toBeVisible();
    await user.keyboard("{Escape}");
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });
    expect(trigger).toHaveFocus();
  });

  it("moves selection with arrow keys and runs a command with Enter", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.keyboard("{Control>}k{/Control}");
    expect(screen.getByRole("dialog")).toBeVisible();
    await user.keyboard("{ArrowDown}{Enter}");
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });
    expect(window.location.hash).toBe("#/pipeline");
    const main = screen.getByRole("main");
    expect(
      within(main).getByRole("heading", { name: PIPELINE_HEADING }),
    ).toBeVisible();
  });
});

describe("navigation", () => {
  beforeEach(() => {
    clearThemeStorage();
    resetDocumentAttrs();
    window.location.hash = "#/overview";
  });

  it("marks the active nav item with aria-current", () => {
    render(<App />);
    const overview = screen.getByRole("button", { name: /^overview$/i });
    expect(overview).toHaveAttribute("aria-current", "page");
    window.location.hash = "#/pipeline";
    window.dispatchEvent(new HashChangeEvent("hashchange"));
  });

  it("updates aria-current when route changes", async () => {
    render(<App />);
    const pipeline = screen.getByRole("button", { name: /^pipeline$/i });
    await userEvent.setup().click(pipeline);
    await waitFor(() => {
      expect(pipeline).toHaveAttribute("aria-current", "page");
    });
  });
});

describe("security surface", () => {
  it("renders no inline script or external URL in the document", () => {
    render(<App />);
    const all = document.querySelectorAll("*");
    for (const el of all) {
      for (const attr of el.attributes) {
        expect(attr.name).not.toBe("onclick");
        if (attr.name === "src" || attr.name === "href") {
          const val = attr.value;
          if (val.startsWith("#") || val === "" || val.startsWith("javascript:")) {
            continue;
          }
          expect(val).not.toMatch(/^https?:\/\//);
        }
      }
    }
    expect(document.querySelectorAll("script").length).toBe(0);
  });
});

describe("App shell", () => {
  beforeEach(() => {
    clearThemeStorage();
    resetDocumentAttrs();
    window.location.hash = "#/overview";
  });

  it("exposes landmarks and skip link to main", () => {
    render(<App />);
    expect(screen.getByRole("navigation")).toBeInTheDocument();
    expect(screen.getByRole("banner")).toBeInTheDocument();
    expect(screen.getByRole("main")).toBeInTheDocument();
    const skip = screen.getByRole("link", { name: /skip to main/i });
    expect(skip).toHaveAttribute("href", "#main-content");
  });

  it("keeps shadcn Button working", () => {
    render(<App />);
    expect(screen.getByRole("button", { name: /continue/i })).toBeInTheDocument();
  });
});