import { IntegrationsPage } from "@/pages/Integrations";
import { Navigate, Route, Routes } from "react-router-dom";
import { RequireAuth } from "@/components/RequireAuth";
import { AppLayout } from "@/components/layout/AppLayout";
import { LoginPage } from "@/pages/Login";
import { SetupPage } from "@/pages/Setup";
import { DashboardPage } from "@/pages/Dashboard";
import { HotspotPage } from "@/pages/Hotspot";
import { HotspotDeviceDetailPage } from "@/pages/HotspotDeviceDetail";
import { HotspotVoucherBatchDetailPage } from "@/pages/HotspotVoucherBatchDetail";
import { DnsPage } from "@/pages/Dns";
import { CertificatesPage } from "@/pages/Certificates";
import { BindnetsPage } from "@/pages/Bindnets";
import { BindnetDetailPage } from "@/pages/BindnetDetail";
import { TunnelsPage } from "@/pages/Tunnels";
import { SettingsPage } from "@/pages/Settings";
import { NginxPage } from "@/pages/Nginx";
import { InventoryPage } from "@/pages/Inventory";
import { FiltersPage } from "@/pages/Filters";
import { DnsQueriesPage } from "@/pages/DnsQueries";
import { DiagnosticsPage } from "@/pages/Diagnostics";
import { StatisticsPage } from "@/pages/Statistics";
import { HomePage } from "@/pages/Home";
import { MonitorPage } from "@/pages/Monitor";
import { FilesPage } from "@/pages/Files";
import { BackupsPage } from "@/pages/Backups";
import { HttpRequestsPage } from "@/pages/HttpRequests";
import { adminHomePath, effectiveHostname } from "@/lib/app-hostname";
import { enableAdminPwa } from "@/lib/pwa";

// Executado uma vez, quando o bundle administrativo é carregado.
enableAdminPwa();

export default function AdminApp() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        path="/setup"
        element={
          <RequireAuth>
            <SetupPage />
          </RequireAuth>
        }
      />
      <Route
        element={
          <RequireAuth>
            <AppLayout />
          </RequireAuth>
        }
      >
        <Route
          index
          element={adminHomePath(effectiveHostname()) === "/nginx" ? <Navigate to="/nginx" replace /> : <HomePage />}
        />
        <Route path="overview" element={<DashboardPage />} />
        <Route path="nginx" element={<NginxPage />} />
        <Route path="hotspot" element={<HotspotPage />} />
        <Route path="hotspot/devices/:mac" element={<HotspotDeviceDetailPage />} />
        <Route path="hotspot/vouchers/batches/:id" element={<HotspotVoucherBatchDetailPage />} />
        <Route path="inventory" element={<InventoryPage />} />
        <Route path="diagnostics" element={<DiagnosticsPage />} />
        <Route path="statistics" element={<StatisticsPage />} />
        <Route path="dns" element={<DnsPage />} />
        <Route path="filters" element={<FiltersPage />} />
        <Route path="dns-queries" element={<DnsQueriesPage />} />
        <Route path="bindnets" element={<BindnetsPage />} />
        <Route path="bindnets/:nodeId" element={<BindnetDetailPage />} />
        <Route path="certificates" element={<CertificatesPage />} />
        <Route path="tunnels" element={<TunnelsPage />} />
        <Route path="integrations" element={<IntegrationsPage />} />
        <Route path="monitor" element={<MonitorPage />} />
        <Route path="files" element={<FilesPage />} />
        <Route path="backups" element={<BackupsPage />} />
        <Route path="http-requests" element={<HttpRequestsPage />} />
        <Route path="settings" element={<SettingsPage />} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
