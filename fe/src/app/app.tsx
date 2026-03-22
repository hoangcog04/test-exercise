import CustomToast from "@/components/custom-toast"

import { AppProviders } from "./providers"
import { AppRouters } from "./routers"

export default function App() {
  return (
    <AppProviders>
      <CustomToast />
      <AppRouters />
    </AppProviders>
  )
}
