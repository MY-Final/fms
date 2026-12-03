import { MutationCache, QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { BrowserRouter, Navigate, Route, Routes, useLocation } from "react-router-dom"
import type { ReactNode } from "react"

import { AppShell } from "@/components/layout/app-shell"
import { SplashScreen } from "@/components/layout/splash"
import { ConfirmProvider } from "@/components/shared/confirm-dialog"
import { ErrorBoundary } from "@/components/shared/error-boundary"
import { Toaster } from "@/components/ui/sonner"
import { AuthProvider, useAuth } from "@/lib/auth"
import { ThemeProvider } from "@/lib/theme"
import { LoginPage } from "@/pages/auth/login-page"
import { RegisterPage } from "@/pages/auth/register-page"
import { SelectTenantPage } from "@/pages/auth/select-tenant-page"
import { InvitePage } from "@/pages/auth/invite-page"
import { OverviewPage } from "@/pages/overview/overview-page"
import { AssetsPage } from "@/pages/assets/assets-page"
import { SubscriptionsPage } from "@/pages/subscriptions/subscriptions-page"
import { NotesPage } from "@/pages/notes/notes-page"
import { CalendarPage } from "@/pages/calendar/calendar-page"
import { TasksPage } from "@/pages/calendar/tasks-page"
import { ShoppingPage } from "@/pages/shopping/shopping-page"
import { BillsPage } from "@/pages/bills/bills-page"
import { NotificationsPage } from "@/pages/notifications/notifications-page"
import { BodyMetricsPage } from "@/pages/medical/body-metrics-page"
import { MedicalMembersPage } from "@/pages/medical/medical-members-page"
import { MedicalVisitsPage } from "@/pages/medical/medical-visits-page"
import { RelayPage } from "@/pages/relay/relay-page"
import { CampaignsPage } from "@/pages/relay/campaigns-page"
import { CustomersPage } from "@/pages/relay/customers-page"
import { RevenuePage } from "@/pages/relay/revenue-page"
import { CheckinPage } from "@/pages/relay/checkin-page"
import { CostPage } from "@/pages/relay/cost-page"
import { BusinessDashboardPage } from "@/pages/relay/dashboard-page"
import { MembersPage } from "@/pages/members/members-page"
import { DictionariesPage } from "@/pages/dict/dict-page"
import { LogsPage } from "@/pages/logs/logs-page"
import { RecyclePage } from "@/pages/recycle/recycle-page"
import { SettingsPage } from "@/pages/settings/settings-page"
import { NotFoundPage } from "@/pages/not-found-page"

let queryClient: QueryClient
queryClient = new QueryClient({
  mutationCache: new MutationCache({
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["logs"] })
      void queryClient.invalidateQueries({ queryKey: ["global-search"] })
      void queryClient.invalidateQueries({ queryKey: ["overview"] })
      void queryClient.invalidateQueries({ queryKey: ["calendar"] })
      void queryClient.invalidateQueries({ queryKey: ["recycle"] })
      void queryClient.invalidateQueries({ queryKey: ["invite-preview"] })
    },
  }),
  defaultOptions: {
    queries: {
      staleTime: 20_000,
      refetchOnWindowFocus: true,
      retry: 0,
    },
    mutations: {
      retry: 0,
    },
  },
})

function RequireAuth({ children }: { children: ReactNode }) {
  const { token, user, loading } = useAuth()
  const location = useLocation()
  if (loading) return <SplashScreen />
  if (!token || !user) {
    const redirect = encodeURIComponent(location.pathname + location.search)
    return <Navigate to={`/login?redirect=${redirect}`} replace />
  }
  if (!user.tenantId) {
    return <Navigate to="/select-tenant" replace />
  }
  return <>{children}</>
}

function RequireSession({ children }: { children: ReactNode }) {
  const { token, user, loading } = useAuth()
  const location = useLocation()
  if (loading) return <SplashScreen />
  if (!token || !user) {
    const redirect = encodeURIComponent(location.pathname + location.search)
    return <Navigate to={`/login?redirect=${redirect}`} replace />
  }
  return <>{children}</>
}

function GuestOnly({ children }: { children: ReactNode }) {
  const { token, user, loading } = useAuth()
  if (loading) return <SplashScreen />
  if (token && user) {
    return <Navigate to={user.tenantId ? "/overview" : "/select-tenant"} replace />
  }
  return <>{children}</>
}

export default function App() {
  return (
    <ThemeProvider>
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <AuthProvider>
            <ConfirmProvider>
              <ErrorBoundary>
                <Routes>
                  <Route
                    path="/login"
                    element={
                      <GuestOnly>
                        <LoginPage />
                      </GuestOnly>
                    }
                  />
                  <Route
                    path="/register"
                    element={
                      <GuestOnly>
                        <RegisterPage />
                      </GuestOnly>
                    }
                  />
                  <Route path="/invite/:code" element={<InvitePage />} />
                  <Route
                    path="/select-tenant"
                    element={
                      <RequireSession>
                        <SelectTenantPage />
                      </RequireSession>
                    }
                  />
                  <Route
                    element={
                      <RequireAuth>
                        <AppShell />
                      </RequireAuth>
                    }
                  >
                    <Route path="/" element={<Navigate to="/overview" replace />} />
                    <Route path="overview" element={<OverviewPage />} />
                    <Route path="assets" element={<AssetsPage />} />
                    <Route path="subscriptions" element={<SubscriptionsPage />} />
                    <Route path="notes" element={<NotesPage />} />
                    <Route path="calendar" element={<CalendarPage />} />
                    <Route path="tasks" element={<TasksPage />} />
                    <Route path="shopping" element={<ShoppingPage />} />
                    <Route path="bills" element={<BillsPage />} />
                    <Route path="notifications" element={<NotificationsPage />} />
                    <Route path="medical/visits" element={<MedicalVisitsPage />} />
                    <Route path="medical/body" element={<BodyMetricsPage />} />
                    <Route path="medical/members" element={<MedicalMembersPage />} />
                    <Route path="relay/recharges" element={<RelayPage />} />
                    <Route path="relay/dashboard" element={<BusinessDashboardPage />} />
                    <Route path="relay/revenues" element={<RevenuePage />} />
                    <Route path="relay/customers" element={<CustomersPage />} />
                    <Route path="relay/campaigns" element={<CampaignsPage />} />
                    <Route path="relay/checkins" element={<CheckinPage />} />
                    <Route path="relay/costs" element={<CostPage />} />
                    <Route path="members" element={<MembersPage />} />
                    <Route path="dictionaries" element={<DictionariesPage />} />
                    <Route path="logs" element={<LogsPage />} />
                    <Route path="recycle" element={<RecyclePage />} />
                    <Route path="settings" element={<SettingsPage />} />
                    <Route path="*" element={<NotFoundPage />} />
                  </Route>
                  <Route path="*" element={<NotFoundPage />} />
                </Routes>
              </ErrorBoundary>
              <Toaster />
            </ConfirmProvider>
          </AuthProvider>
        </BrowserRouter>
      </QueryClientProvider>
    </ThemeProvider>
  )
}
