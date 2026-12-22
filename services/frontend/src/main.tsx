import React from "react";
import ReactDOM from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { Toaster } from "sonner";
import { OperationsProvider } from "@/components/tasks/useOperations";
import App from "./App";
import { ThemeProvider } from "@/components/ThemeProvider";
import { ErrorBoundary } from "@/components/ErrorBoundary";
import { AppCrashFallback } from "@/components/AppCrashFallback";
import { appSurfaceForHostname, effectiveHostname } from "@/lib/app-hostname";
import "./index.css";

const appSurface = appSurfaceForHostname(effectiveHostname());
document.title =
  appSurface === "portal"
    ? "Bindnet — Minha conexão"
    : appSurface === "admin"
      ? "Bindnet — Administração"
      : "Bindnet";

const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
});

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <ErrorBoundary fallback={<AppCrashFallback />}>
      <ThemeProvider>
        <QueryClientProvider client={queryClient}>
          <BrowserRouter>
            <OperationsProvider>
              <App />
            </OperationsProvider>
          </BrowserRouter>
          <Toaster richColors position="top-right" />
        </QueryClientProvider>
      </ThemeProvider>
    </ErrorBoundary>
  </React.StrictMode>,
);
