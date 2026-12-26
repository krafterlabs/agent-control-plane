import { useApp } from "@/app/AppContext";
import { useTheme } from "@/lib/theme/ThemeProvider";
import type { Density, ThemeMode } from "@/lib/theme/constants";

export function AppearanceCard() {
  const app = useApp();
  const { mode, density } = useTheme();
  return (
    <section className="tile" aria-labelledby="t-appearance">
      <h2 id="t-appearance">Appearance</h2>
      <label className="setting">
        <span>Theme</span>
        <select className="field" value={mode} onChange={(e) => app.chooseTheme(e.target.value as ThemeMode)}>
          <option value="dark">Dark</option>
          <option value="light">Light</option>
          <option value="auto">Auto</option>
        </select>
      </label>
      <label className="setting">
        <span>Density</span>
        <select className="field" value={density} onChange={(e) => app.chooseDensity(e.target.value as Density)}>
          <option value="compact">Compact</option>
          <option value="comfortable">Comfortable</option>
        </select>
      </label>
      <label className="setting">
        <span>Browser notifications</span>
        <input type="checkbox" className="justify-self-start" checked={app.notify} onChange={(e) => app.setNotify(e.target.checked)} />
      </label>
      <label className="setting">
        <span>Single-key shortcuts</span>
        <input type="checkbox" className="justify-self-start" checked={app.shortcuts} onChange={(e) => app.setShortcuts(e.target.checked)} />
      </label>
      <div className="foot-note">{app.canAct ? "Saved to config.yml. The shortcuts switch stays in this browser." : "Kept in this browser. A value saved in config.yml returns on reload."}</div>
    </section>
  );
}
