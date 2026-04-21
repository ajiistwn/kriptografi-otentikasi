import { UserData } from '@/types/profile-type'
import apiClient from '../lib/axios'

// Re-export types
export type { UserData }

export async function getUserData(): Promise<UserData> {
  const response = await apiClient.get('user/profile')
  return response.data
}


