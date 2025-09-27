import { API_URL } from "@env"
import { ApiError } from "./types"
import { SignupFormInputs } from "@/src/app/(auth)/signup"
import { apiFetch } from "./client"
import { LoginFormInputs } from "@/src/app/(auth)/login"



export const signupUser = async (data: SignupFormInputs) => {
  const signupData = await apiFetch<{ refresh_token: string, access_token: string }>({ endpoint: "auth/signup", options: { body: JSON.stringify(data) } })
  if (signupData.isOk()) {
    return signupData.value
  } else if (signupData.isErr()) {
    return signupData.error
  }
}

export const loginUser = async (data: LoginFormInputs) => {
  const signupData = await apiFetch<{ refresh_token: string, access_token: string }>({ endpoint: "auth/signin", options: { body: JSON.stringify(data) } })
  if (signupData.isOk()) {
    return signupData.value
  } else if (signupData.isErr()) {
    return signupData.error
  }
}

export const validateAccessToken = async (accessToken: string) => {
  const accessTokenData = await apiFetch(
    {
      endpoint: "auth/validateAccessToken",
      options: {
        body: JSON.stringify({ access_token: accessToken }),
        method: "POST"
      }
    }
  )
  if (accessTokenData.isOk()) {
    return accessTokenData.value
  } else if (accessTokenData.isErr()) {
    return accessTokenData.error
  }
}

export const validateRefreshToken = async (refreshToken: string) => {
  const accessTokenData = await apiFetch(
    {
      endpoint: "auth/validateRefreshToken",
      options: {
        body: JSON.stringify({ refresh_token: refreshToken })
      }
    }
  )
  if (accessTokenData.isOk()) {
    return accessTokenData.value
  } else if (accessTokenData.isErr()) {
    return accessTokenData.error
  }
}
