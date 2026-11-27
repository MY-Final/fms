export type BillCycle = 'MONTHLY' | 'QUARTERLY' | 'YEARLY' | 'ONCE'
export type BillStatus = 'ACTIVE' | 'PAUSED' | 'FINISHED'

export interface BillItemVO {
  id: string
  name: string
  category: string
  amount: number | null
  cycle: BillCycle
  nextDueDate: string
  remindDays: number
  autoPay: boolean
  paymentChannel: string | null
  status: BillStatus
  remark: string | null
  createTime: string | null
  updateTime: string | null
}

export interface BillPaymentVO {
  id: string
  billId: string
  billName: string
  dueDate: string
  amount: number
  paidDate: string
  paymentChannel: string | null
  paidBy: string | null
  paidByName: string | null
  remark: string | null
  createTime: string | null
}

export interface BillItemPayload {
  name: string
  category?: string | null
  amount?: number | null
  cycle?: BillCycle
  nextDueDate: string
  remindDays?: number
  autoPay?: boolean
  paymentChannel?: string | null
  remark?: string
}

export interface BillPayPayload {
  amount: number
  paidDate?: string
  paymentChannel?: string | null
  remark?: string
}
