import heroUINativePlugin from 'heroui-native/tailwind-plugin';

/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    // Your app files
    "./src/**/*.{js,jsx,ts,tsx}",
    // HeroUI Native
    "./node_modules/heroui-native/lib/**/*.{js,ts,jsx,tsx}",
  ],
  presets: [require("nativewind/preset")],
  theme: {
    extend: {
      colors: {
        background: {
          50: '#eaf2ff',
          100: '#c5d8ff',
          200: '#9bbfff',
          300: '#6096ff',
          400: '#2f78ff',
          500: '#2563EB', // base brand blue
          600: '#1f4ec4',
          700: '#173b91',
          800: '#0f2860',
          900: '#081730',
        },
      },
      fontFamily: {
        normal: ['Inter_400Regular'],
        medium: ['Inter_500Medium'],
        semibold: ['Inter_600SemiBold'],
        bold: ['Inter_700Bold'],
      },
    },
  },
  plugins: [heroUINativePlugin],
}
