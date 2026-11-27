import { Toaster as SonnerToaster, toast } from "sonner"

function Toaster() {
  return (
    <SonnerToaster
      position="top-center"
      richColors
      closeButton
      toastOptions={{
        className: "!rounded-lg !border-border !text-[13px]",
      }}
    />
  )
}

export { Toaster, toast }
