import { api } from "@/api/http"
import type { PageResult } from "@/types/api"

export type MedicalRelation = "SELF" | "SPOUSE" | "PARENT" | "CHILD" | "OTHER"
export type MedicalBloodType = "A" | "B" | "AB" | "O" | "UNKNOWN"
export type MedicalVisitType = "OUTPATIENT" | "EMERGENCY" | "INPATIENT" | "CHECKUP" | "ONLINE"
export type MedicalReimburseStatus = "NONE" | "PENDING" | "REIMBURSED" | "REJECTED"
export type MedicalVisibility = "FAMILY" | "PRIVATE"
export type MedicalFeeType =
  | "REGISTRATION"
  | "EXAM"
  | "MEDICINE"
  | "TREATMENT"
  | "HOSPITALIZATION"
  | "CHECKUP"
  | "OTHER"

export interface MedicalMemberVO {
  id: string
  name: string
  relation: MedicalRelation
  boundUserId: string | null
  gender: number
  birthDate: string | null
  bloodType: MedicalBloodType
  allergies: string | null
  chronicConditions: string | null
  remark: string | null
  visitCount: number
  totalSpent: number
  createTime: string
  updateTime: string
}

export interface MedicalMemberPayload {
  name: string
  relation: MedicalRelation
  gender?: number
  birthDate?: string | null
  bloodType?: MedicalBloodType
  allergies?: string
  chronicConditions?: string
  remark?: string
}

export interface MedicalVisitVO {
  id: string
  memberId: string
  memberName: string
  visitType: MedicalVisitType
  visitDate: string
  hospital: string
  department: string | null
  doctor: string | null
  diagnosis: string | null
  treatmentSummary: string | null
  followUpDate: string | null
  remindDays: number
  totalAmount: number
  insuranceAmount: number
  selfPayAmount: number
  commercialAmount: number
  reimburseStatus: MedicalReimburseStatus
  visibility: MedicalVisibility
  remark: string | null
  createTime: string
  updateTime: string
}

export interface MedicalVisitPayload {
  memberId: string
  visitType: MedicalVisitType
  visitDate: string
  hospital: string
  department?: string
  doctor?: string
  diagnosis?: string
  treatmentSummary?: string
  followUpDate?: string | null
  remindDays?: number
  totalAmount: number
  insuranceAmount: number
  selfPayAmount: number
  commercialAmount: number
  reimburseStatus: MedicalReimburseStatus
  visibility: MedicalVisibility
  remark?: string
}

export interface MedicalVisitStatsVO {
  visitCount: number
  totalAmount: number
  insuranceAmount: number
  selfPayAmount: number
  commercialAmount: number
  pendingReimburseCount: number
  upcomingFollowUpCount: number
}

export interface MedicalExpenseVO {
  id: string
  memberId: string
  memberName: string
  visitId: string | null
  feeType: MedicalFeeType
  itemName: string
  amount: number
  payChannel: string | null
  paidDate: string
  reimbursable: boolean
  remark: string | null
  createTime: string
}

export interface MedicalExpensePayload {
  memberId: string
  visitId?: string | null
  feeType: MedicalFeeType
  itemName: string
  amount: number
  payChannel?: string
  paidDate: string
  reimbursable?: boolean
  remark?: string
}

export function listMedicalMembers() {
  return api.get<MedicalMemberVO[]>("/medical/members")
}

export function createMedicalMember(payload: MedicalMemberPayload) {
  return api.post<string>("/medical/members", payload)
}

export function updateMedicalMember(id: string, payload: MedicalMemberPayload) {
  return api.put<null>(`/medical/members/${id}`, payload)
}

export function deleteMedicalMember(id: string) {
  return api.delete<null>(`/medical/members/${id}`)
}

export function pageMedicalVisits(params: Record<string, string | number | undefined>) {
  return api.get<PageResult<MedicalVisitVO>>("/medical/visits", { params })
}

export function getMedicalVisitStats() {
  return api.get<MedicalVisitStatsVO>("/medical/visits/stats")
}

export function createMedicalVisit(payload: MedicalVisitPayload) {
  return api.post<string>("/medical/visits", payload)
}

export function updateMedicalVisit(id: string, payload: MedicalVisitPayload) {
  return api.put<null>(`/medical/visits/${id}`, payload)
}

export function deleteMedicalVisit(id: string) {
  return api.delete<null>(`/medical/visits/${id}`)
}

export function listMedicalExpenses(params?: { visitId?: string; memberId?: string }) {
  return api.get<MedicalExpenseVO[]>("/medical/expenses", { params })
}

export function createMedicalExpense(payload: MedicalExpensePayload) {
  return api.post<string>("/medical/expenses", payload)
}

export function deleteMedicalExpense(id: string) {
  return api.delete<null>(`/medical/expenses/${id}`)
}

export interface MedicalBodyGoalVO {
  memberId: string
  heightCm: number | null
  startWeightKg: number | null
  targetWeightKg: number | null
  targetDate: string | null
  remark: string | null
}

export interface MedicalBodyGoalPayload {
  memberId: string
  heightCm?: number | null
  startWeightKg?: number | null
  targetWeightKg?: number | null
  targetDate?: string | null
  remark?: string
}

export interface MedicalBodyLogVO {
  id: string
  memberId: string
  recordDate: string
  weightKg: number
  bodyFatPct: number | null
  waistCm: number | null
  bmi: number | null
  remark: string | null
  createTime: string
}

export interface MedicalBodyLogPayload {
  memberId: string
  recordDate: string
  weightKg: number
  bodyFatPct?: number | null
  waistCm?: number | null
  remark?: string
}

export interface MedicalBodyOverviewVO {
  goal: MedicalBodyGoalVO
  latestWeightKg: number | null
  latestBmi: number | null
  bmiLabel: string
  latestBodyFat: number | null
  latestWaistCm: number | null
  changeFromStart: number | null
  toTarget: number | null
  logCount: number
  logs: MedicalBodyLogVO[]
}

export function getMedicalBodyOverview(memberId: string) {
  return api.get<MedicalBodyOverviewVO>("/medical/body/overview", { params: { memberId } })
}

export function upsertMedicalBodyGoal(payload: MedicalBodyGoalPayload) {
  return api.put<null>("/medical/body/goal", payload)
}

export function createMedicalBodyLog(payload: MedicalBodyLogPayload) {
  return api.post<string>("/medical/body/logs", payload)
}

export function deleteMedicalBodyLog(id: string) {
  return api.delete<null>(`/medical/body/logs/${id}`)
}
