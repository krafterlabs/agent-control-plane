import { AppProvider } from "@/app/AppContext";
import { AppShell } from "@/components/AppShell";
import { ThemeProvider } from "@/lib/theme/ThemeProvider";

export default function App() {
  return (
    <ThemeProvider>
      <AppProvider>
        <AppShell />
      </AppProvider>
    </ThemeProvider>
  );
}
