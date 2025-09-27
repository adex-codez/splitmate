import { SplashScreen, Stack, useRouter } from "expo-router";
import '../../global.css';
import { useEffect } from "react";
import { useFonts, Inter_400Regular, Inter_700Bold, Inter_600SemiBold, Inter_500Medium } from "@expo-google-fonts/inter";
import Providers from "../providers/providers";
import AsyncStorage from "@react-native-async-storage/async-storage"
import { validateAccessToken, validateRefreshToken } from "../lib/api/auth";
import * as SecureStore from "expo-secure-store"

export default function RootLayout() {
  const [loaded, error] = useFonts([
    Inter_500Medium,
    Inter_600SemiBold,
    Inter_700Bold,
    Inter_400Regular
  ])
  const router = useRouter()

  useEffect(() => {
    if (loaded || error) {
      SplashScreen.hideAsync()
    }

    const checkAuth = async () => {
      await AsyncStorage.clear()
      /* const hasSignedUp = await AsyncStorage.getItem("has_signedup")
      if (!hasSignedUp) {
        router.navigate("/signup")
        return
      } */
      const accessToken = await AsyncStorage.getItem("access_token")
      if (!accessToken) {
        console.log("access token not found")
        router.navigate("/login")
      } else {
        const res = await validateAccessToken(accessToken).catch(err => {
          return null;
        });

        if (!res) {
          router.navigate("/login");
          return;
        }

        switch (res?.type) {
          case "SUCCESS": {
            router.navigate("/")
            break;
          }
          case "UNAUTHORIZED": {
            const refreshToken = await SecureStore.getItemAsync("refresh_token")
            if (!refreshToken) {
              router.navigate("/login")
              return
            }
            const refreshTokenRes = await validateRefreshToken(refreshToken)
            switch (refreshTokenRes?.type) {
              case "SUCCESS":
                router.navigate("/")
                break;
              case "INVALID_INPUT":
                throw new Error("Access token should be gotten")
              case "UNAUTHORIZED":
                router.navigate("/login")
                break
            }
            break

          }
          case "INVALID_INPUT":
            throw new Error("Access token should be gotten")
        }
      }



    }

    checkAuth()

  }, [loaded, error])

  if (!loaded || error) {
    return null
  }
  return (
    <Providers>
      <Stack screenOptions={{ headerShown: false }}>
        <Stack.Screen name="index" />
        <Stack.Screen name="(auth)" />
      </Stack>
    </Providers>
  );
}

