import { API_URL } from "@env"
import { err, ok } from "neverthrow"
import { ApiError, ApiSuccess } from "./types";

const APIERRORTYPES = {
  SERVER_ERROR: "SERVER_ERROR",
  INVALID_INPUT: "INVALID_INPUT",
  UNAUTHORIZED: "UNAUTHORIZED"
} as const

const SUCCESS = "SUCCESS" as const



export async function apiFetch<T>({ endpoint, options }: { endpoint: string, options?: RequestInit }) {

  const res = await fetch(`${API_URL}/${endpoint}`, {
    headers: { "Content-Type": "application/json" },
    ...options
  })



  if (!res.ok) {
    const errorBody = await res.json() as ApiError;
    if (res.status === 400) {
      return err({ type: APIERRORTYPES.INVALID_INPUT, error: errorBody.error })
    } else if (res.status === 401) {
      return err({ type: APIERRORTYPES.UNAUTHORIZED, error: errorBody.error })
    } else if (res.status === 500) {
      return err({ type: APIERRORTYPES.UNAUTHORIZED, error: errorBody.error })
    }
  }

  const data = await res.json() as ApiSuccess<T>;


  const { message, ...remainingData } = data
  return ok({ type: SUCCESS, message: message, remainingData })

}

