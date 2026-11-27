export type BadgeTone =
  | "default"
  | "secondary"
  | "destructive"
  | "outline"
  | "success"
  | "warning"
  | "info"
  | "muted"
  | "violet"

export function assetStatusTone(status: string): BadgeTone {
  switch (status) {
    case "IN_USE":
      return "success"
    case "LENT":
      return "info"
    case "REPAIRING":
    case "DEPLETED":
      return "warning"
    case "LOST":
      return "destructive"
    default:
      return "muted"
  }
}

export function subscriptionStatusTone(status: string): BadgeTone {
  switch (status) {
    case "ACTIVE":
      return "success"
    case "EXPIRING":
      return "warning"
    case "EXPIRED":
      return "destructive"
    case "PAUSED":
      return "info"
    case "CANCELLED":
      return "muted"
    default:
      return "muted"
  }
}

export function billStatusTone(status: string): BadgeTone {
  switch (status) {
    case "ACTIVE":
      return "success"
    case "PAUSED":
      return "warning"
    default:
      return "muted"
  }
}

export function shoppingStatusTone(status: string): BadgeTone {
  return status === "TODO" ? "info" : "muted"
}

export function relayStatusTone(status: string): BadgeTone {
  switch (status) {
    case "PAID":
      return "success"
    case "PENDING":
      return "warning"
    case "REFUNDED":
      return "muted"
    default:
      return "muted"
  }
}

export function calendarStatusTone(status: string): BadgeTone {
  switch (status) {
    case "DONE":
      return "success"
    case "CANCELLED":
      return "muted"
    default:
      return "info"
  }
}

export function priorityTone(priority: string): BadgeTone {
  switch (priority) {
    case "HIGH":
      return "destructive"
    case "LOW":
      return "muted"
    default:
      return "secondary"
  }
}
