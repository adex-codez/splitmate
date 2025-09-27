import type { PropsWithChildren } from "react"
import { HeroUINativeProvider } from 'heroui-native';
import { StyleSheet } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';

const Providers = (props: PropsWithChildren) => {
  return (
    <GestureHandlerRootView style={styles.root}>
      <HeroUINativeProvider>
        {props.children}
      </HeroUINativeProvider>
    </GestureHandlerRootView>
  )
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
  },
});

export default Providers
