<template>
  <div class="px-4 sm:px-0">
    <!-- Header -->
    <div class="mb-8">
      <h1 class="text-3xl font-bold text-gray-900">แดชบอร์ด</h1>
      <p class="mt-2 text-gray-600">ภาพรวมระบบจัดการเบอร์มือถือ</p>
    </div>

    <!-- Stats Overview -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div class="card">
        <div class="flex items-center">
          <div class="p-3 bg-blue-100 rounded-full">
            <svg class="w-6 h-6 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z"></path>
            </svg>
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-600">เบอร์ทั้งหมด</p>
            <p class="text-2xl font-bold text-gray-900">{{ stats.total }}</p>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="flex items-center">
          <div class="p-3 bg-green-100 rounded-full">
            <svg class="w-6 h-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"></path>
            </svg>
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-600">ใช้งานปกติ</p>
            <p class="text-2xl font-bold text-gray-900">{{ stats.active }}</p>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="flex items-center">
          <div class="p-3 bg-yellow-100 rounded-full">
            <svg class="w-6 h-6 text-yellow-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L5.081 16.5c-.77.833.192 2.5 1.732 2.5z"></path>
            </svg>
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-600">ใกล้หมดอายุ</p>
            <p class="text-2xl font-bold text-yellow-600">{{ stats.expiring }}</p>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="flex items-center">
          <div class="p-3 bg-red-100 rounded-full">
            <svg class="w-6 h-6 text-red-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z"></path>
            </svg>
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-600">หมดอายุแล้ว</p>
            <p class="text-2xl font-bold text-red-600">{{ stats.expired }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Menu Cards - Hidden -->
    <!-- <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8" style="display: none;"> -->

    <!-- Recent Activity -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- ใกล้หมดอายุ -->
      <div class="card">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-lg font-semibold text-gray-900">โปรใกล้หมดอายุ</h3>
          <NuxtLink to="/expiring" class="text-blue-600 hover:text-blue-800 text-sm">
            ดูทั้งหมด →
          </NuxtLink>
        </div>
        <div v-if="loading" class="text-center py-4">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600 mx-auto"></div>
        </div>
        <div v-else-if="expiringNumbers.length === 0" class="text-center py-4 text-gray-500">
          ไม่มีโปรที่ใกล้หมดอายุ
        </div>
        <div v-else class="space-y-3">
          <div v-for="item in expiringNumbers.slice(0, 5)" :key="item.id"
               class="flex justify-between items-center p-3 bg-yellow-50 rounded-lg">
            <div>
              <p class="font-medium text-gray-900">{{ item.phone_number }}</p>
              <p class="text-sm text-gray-600">{{ item.promotion }}</p>
              <p class="text-xs text-gray-500">หมวด: {{ item.category }}</p>
            </div>
            <div class="text-right">
              <p class="text-sm font-medium text-yellow-600">
                {{ getDaysLeft(item.expiry_date) }}
              </p>
              <p class="text-xs text-gray-500">วันหมดอายุโปร:</p>
              <p class="text-xs font-medium text-gray-700">{{ formatDate(item.expiry_date) }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- หมดอายุแล้ว -->
      <div class="card">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-lg font-semibold text-gray-900">โปรหมดอายุแล้ว</h3>
          <NuxtLink to="/manage?filter=expired" class="text-red-600 hover:text-red-800 text-sm">
            ดูทั้งหมด →
          </NuxtLink>
        </div>
        <div v-if="loading" class="text-center py-4">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-red-600 mx-auto"></div>
        </div>
        <div v-else-if="expiredNumbers.length === 0" class="text-center py-4 text-gray-500">
          ไม่มีโปรที่หมดอายุแล้ว
        </div>
        <div v-else class="space-y-3">
          <div v-for="item in expiredNumbers.slice(0, 5)" :key="item.id"
               class="flex justify-between items-center p-3 bg-red-50 rounded-lg">
            <div>
              <p class="font-medium text-gray-900">{{ item.phone_number }}</p>
              <p class="text-sm text-gray-600">{{ item.promotion }}</p>
              <p class="text-xs text-gray-500">หมวด: {{ item.category }}</p>
            </div>
            <div class="text-right">
              <p class="text-sm font-medium text-red-600">
                หมดอายุแล้ว
              </p>
              <p class="text-xs text-gray-500">วันหมดอายุโปร:</p>
              <p class="text-xs font-medium text-gray-700">{{ formatDate(item.expiry_date) }}</p>
              <p class="text-xs text-red-500">{{ getExpiredDays(item.expiry_date) }} วันแล้ว</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { format, differenceInDays } from 'date-fns'
import th from 'date-fns/locale/th/index.js'

const { getSubscriptions, getExpiringSoon } = useApi()

const stats = ref({
  total: 0,
  active: 0,
  expiring: 0,
  expired: 0
})

const expiringNumbers = ref([])
const expiredNumbers = ref([])
const categoryStats = ref([])
const loading = ref(true)

const loadDashboardData = async () => {
  loading.value = true
  try {
    // Load all subscriptions for stats
    const allSubs = await getSubscriptions({ limit: 1000 })
    const subscriptions = allSubs.data

    // Calculate stats
    const now = new Date()
    stats.value.total = subscriptions.length
    stats.value.active = subscriptions.filter(sub => {
      const expiry = new Date(sub.expiry_date)
      return differenceInDays(expiry, now) > 5
    }).length
    stats.value.expiring = subscriptions.filter(sub => {
      const expiry = new Date(sub.expiry_date)
      const days = differenceInDays(expiry, now)
      return days >= 0 && days <= 5
    }).length
    stats.value.expired = subscriptions.filter(sub => {
      const expiry = new Date(sub.expiry_date)
      return differenceInDays(expiry, now) < 0
    }).length

    // Load expiring numbers
    expiringNumbers.value = await getExpiringSoon(5)

    // Load expired numbers - Initial load
    await loadExpiredNumbers()

    // Calculate category stats
    const categoryCount = {}
    subscriptions.forEach(sub => {
      categoryCount[sub.category] = (categoryCount[sub.category] || 0) + 1
    })
    categoryStats.value = Object.entries(categoryCount)
      .map(([category, count]) => ({ category, count }))
      .sort((a, b) => b.count - a.count)

  } catch (error) {
    console.error('Error loading dashboard data:', error)
  } finally {
    loading.value = false
  }
}

const getDaysLeft = (expiryDate) => {
  const now = new Date()
  const expiry = new Date(expiryDate)
  const daysLeft = differenceInDays(expiry, now)

  if (daysLeft < 0) return 'หมดอายุแล้ว'
  if (daysLeft === 0) return 'หมดอายุวันนี้'
  if (daysLeft === 1) return 'หมดอายุพรุ่งนี้'
  return `เหลือ ${daysLeft} วัน`
}

const formatDate = (dateString) => {
  return format(new Date(dateString), 'dd/MM/yyyy', { locale: th })
}

const getExpiredDays = (expiryDate) => {
  const now = new Date()
  const expiry = new Date(expiryDate)
  const daysExpired = Math.abs(differenceInDays(expiry, now))
  return daysExpired
}

const loadExpiredNumbers = async () => {
  try {
    // Fetch all subscriptions to filter expired ones
    const allSubs = await getSubscriptions({ limit: 1000 })
    const subscriptions = allSubs.data || []
    const now = new Date()

    // Filter expired subscriptions (expiry_date < today)
    expiredNumbers.value = subscriptions.filter(sub => {
      const expiry = new Date(sub.expiry_date)
      return differenceInDays(expiry, now) < 0
    }).sort((a, b) => new Date(a.expiry_date) - new Date(b.expiry_date)) // Sort by expiry date (oldest first)

    console.log('Loaded expired numbers:', expiredNumbers.value.length)
  } catch (error) {
    console.error('Error loading expired numbers:', error)
    expiredNumbers.value = []
  }
}

onMounted(() => {
  loadDashboardData()
})

// Set page title
useHead({
  title: 'แดชบอร์ด - ระบบจัดการเบอร์มือถือ'
})
</script>