import { Container } from '@/src/components/Container'
import { Button, TextField } from 'heroui-native'
import { Text, TextInput, View } from 'react-native'
import { Controller, useForm } from 'react-hook-form'
import GoogleLogo from "@/assets/googlelogo.svg"
import AppleLogo from "@/assets/applelogo.svg"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { Link } from 'expo-router'

const signupSchema = z.object({
  firstname: z.string().max(50, { message: "Cannot be greater than 50 characters" }),
  lastname: z.string().max(50, { message: "Cannot be greater than 50 characters" }),
  email: z.string().email({ message: "Enter a valid email" }),
  password: z.string()
    .min(8, { message: "Must be at least 8 letters long" })
    .max(15, { message: "Must be at most 15 letters long" })
    .regex(/^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]$/, { message: "Must have a least one uppercase, one number and one special character" })
})

export type SignupFormInputs = z.infer<typeof signupSchema>;


const signup = () => {
  const { control, formState: { errors }, handleSubmit } = useForm<SignupFormInputs>({ resolver: zodResolver(signupSchema) })
  const onSubmit = handleSubmit(async (data) => console.log(data))
  return (
    <Container>
      <View className='gap-8 pt-[20%]'>
        <View className=''>
          <Text className='text-3xl font-bold mb-12 text-center'>Sign up to start your journey on making bill splitting simple</Text>
          <View className='gap-8'>
            <View className='gap-2'>
              <Controller name='firstname' control={control} render={({ field: { onChange, onBlur, value } }) => (
                <TextInput className="rounded-full py-5 px-4 bg-white" placeholder='Enter your firstname' autoCapitalize='none' value={value} onBlur={onBlur} onChangeText={onChange} />
              )} />
              {errors.firstname && <Text className='text-red-600'>{errors.firstname.message}</Text>}
            </View>
            <View className='gap-2'>
              <Controller name='lastname' control={control} render={({ field: { onChange, onBlur, value } }) => (
                <TextInput className="rounded-full py-5 px-4 bg-white" placeholder='Enter your lastname' autoCapitalize='none' value={value} onBlur={onBlur} onChangeText={onChange} />
              )} />
              {errors.lastname && <Text className='text-red-600'>{errors.lastname.message}</Text>}
            </View>
            <View className='gap-2'>
              <Controller name='email' control={control} render={({ field: { onChange, onBlur, value } }) => (
                <TextInput className="rounded-full py-5 px-4 bg-white" placeholder='Enter your email' autoCapitalize='none' value={value} onBlur={onBlur} onChangeText={onChange} />
              )} />
              {errors.email && <Text className='text-red-600'>{errors.email.message}</Text>}
            </View>
            <View className='gap-2'>
              <Controller name='password' control={control} render={({ field: { onChange, onBlur, value } }) => (
                <TextInput className="rounded-full py-5 px-4 bg-white" secureTextEntry placeholder='Enter your password' autoCapitalize='none' value={value} onBlur={onBlur} onChangeText={onChange} />
              )} />
              {errors.password && <Text className='text-red-600'>{errors.password.message}</Text>}
            </View>
          </View>
        </View>

        <Button className='rounded-full bg-background-700' onPress={onSubmit}>
          <Button.LabelContent className=''><Text className='text-white'>Sign Up</Text></Button.LabelContent>
        </Button>

        <View className='mt-3 gap-4'>
          <Text className='text-center'>Or Login with</Text>
          <View className='flex-row gap-4'>
            <Button variant='tertiary' className='rounded-full w-1/2'>
              <Button.StartContent>
                <GoogleLogo width={24} height={24} />
              </Button.StartContent>
              <Button.LabelContent>Google</Button.LabelContent>
            </Button>
            <Button variant='tertiary' className='rounded-full w-1/2'>
              <Button.StartContent>
                <AppleLogo width={24} height={24} />
              </Button.StartContent>
              <Button.LabelContent>Apple</Button.LabelContent>
            </Button>
          </View>
        </View>
        <Text className='text-center'>Already have an account? <Link className='text-background-600' href="/login">Login</Link></Text>
      </View>
    </Container>
  )
}

export default signup
