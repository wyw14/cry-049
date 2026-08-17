import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useUserStore = defineStore('user', () => {
  const currentUserId = ref<string>(localStorage.getItem('pattern-user-id') || 'user-admin')
  const currentRole = ref<string>('admin')

  function setUserId(id: string) {
    currentUserId.value = id
    localStorage.setItem('pattern-user-id', id)
  }

  return { currentUserId, currentRole, setUserId }
})
