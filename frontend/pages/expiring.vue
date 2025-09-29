<template>
  <div class="px-4 sm:px-0">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">โปรโมชั่นที่ใกล้หมดอายุ</h1>
      <p class="mt-2 text-gray-600">แสดงโปรโมชั่นที่จะหมดอายุภายในระยะเวลาที่กำหนด</p>
    </div>

    <!-- Filter -->
    <div class="card mb-6">
      <div class="flex items-center space-x-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">
            ช่วงเวลาแจ้งเตือน
          </label>
          <select v-model="daysThreshold" @change="loadExpiring" class="form-select">
            <option value="1">1 วัน</option>
            <option value="3">3 วัน</option>
            <option value="5">5 วัน</option>
            <option value="7">7 วัน</option>
            <option value="14">14 วัน</option>
            <option value="30">30 วัน</option>
          </select>
        </div>
        <div class="flex items-end">
          <button @click="loadExpiring" class="btn-primary">
            🔄 รีเฟรช
          </button>
        </div>
      </div>
    </div>

    <!-- Expiring Subscriptions -->
    <div class="card">
      <div v-if="loading" class="text-center py-8">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
        <p class="mt-2 text-gray-600">กำลังโหลด...</p>
      </div>

      <div v-else-if="expiringSubscriptions.length === 0" class="text-center py-8">
        <div class="text-green-500 text-6xl mb-4">✅</div>
        <h3 class="text-lg font-medium text-gray-900 mb-2">ไม่มีโปรโมชั่นที่ใกล้หมดอายุ</h3>
        <p class="text-gray-500">ในช่วงเวลา {{ daysThreshold }} วันข้างหน้า</p>
      </div>

      <div v-else>
        <div class="mb-4 p-4 bg-yellow-50 border border-yellow-200 rounded-lg">
          <div class="flex items-center">
            <div class="text-yellow-500 text-xl mr-3">⚠️</div>
            <div>
              <h3 class="text-sm font-medium text-yellow-800">
                พบ {{ expiringSubscriptions.length }} โปรโมชั่นที่ใกล้หมดอายุ
              </h3>
              <p class="text-xs text-yellow-700 mt-1">
                ภายใน {{ daysThreshold }} วันข้างหน้า
              </p>
            </div>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  เบอร์มือถือ
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  หมวดหมู่
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  ค่าย
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  โปรโมชั่น
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  ราคา
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  วันหมดอายุ
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  เหลือเวลา
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  จัดการ
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr v-for="subscription in expiringSubscriptions" :key="subscription.id" class="hover:bg-yellow-50">
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                  {{ subscription.phone_number }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ subscription.category }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ subscription.carrier }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ subscription.promotion }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ formatPrice(subscription.price) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ formatDate(subscription.expiry_date) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="getDaysLeftClass(subscription.expiry_date)" class="px-2 py-1 text-xs font-semibold rounded-full">
                    {{ getDaysLeft(subscription.expiry_date) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-2">
                  <NuxtLink
                    :to="`/edit/${subscription.id}`"
                    class="text-blue-600 hover:text-blue-900"
                  >
                    ต่ออายุ
                  </NuxtLink>
                  <button
                    @click="sendReminder(subscription)"
                    class="text-green-600 hover:text-green-900"
                  >
                    แจ้งเตือน
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { format, differenceInDays } from 'date-fns'
import th from 'date-fns/locale/th/index.js'

const { getExpiringSoon } = useApi()

const expiringSubscriptions = ref([])
const loading = ref(false)
const daysThreshold = ref(5)

const loadExpiring = async () => {
  loading.value = true
  try {
    expiringSubscriptions.value = await getExpiringSoon(daysThreshold.value)
  } catch (error) {
    console.error('Error loading expiring subscriptions:', error)
  } finally {
    loading.value = false
  }
}

const formatPrice = (price) => {
  return new Intl.NumberFormat('th-TH', {
    style: 'currency',
    currency: 'THB'
  }).format(price)
}

const formatDate = (dateString) => {
  return format(new Date(dateString), 'dd/MM/yyyy', { locale: th })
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

const getDaysLeftClass = (expiryDate) => {
  const now = new Date()
  const expiry = new Date(expiryDate)
  const daysLeft = differenceInDays(expiry, now)

  if (daysLeft < 0) return 'bg-red-100 text-red-800'
  if (daysLeft <= 1) return 'bg-red-100 text-red-800'
  if (daysLeft <= 3) return 'bg-yellow-100 text-yellow-800'
  return 'bg-orange-100 text-orange-800'
}

const sendReminder = (subscription) => {
  // This would typically send a manual reminder
  alert(`ส่งการแจ้งเตือนสำหรับเบอร์ ${subscription.phone_number} แล้ว`)
}

onMounted(() => {
  loadExpiring()
})
</script>