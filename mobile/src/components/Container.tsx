import type { PropsWithChildren } from "react"
import { ScrollView, View } from "react-native"
import { SafeAreaView } from "react-native-safe-area-context"

export const Container = (props: PropsWithChildren) => {
  return (
    <SafeAreaView>
      <ScrollView className="px-6">{props.children}</ScrollView>
    </SafeAreaView>
  )
}
