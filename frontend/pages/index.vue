<template>
  <div class="px-4 sm:px-0">
    <!-- Redirect Notice -->
    <div class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto mb-4"></div>
      <p class="text-gray-600 mb-4">กำลังเปลี่ยนเส้นทางไปยังแดชบอร์ด...</p>
      <NuxtLink to="/dashboard" class="btn-primary">
        ไปยังแดชบอร์ด →
      </NuxtLink>
    </div>

    <div class="mb-6" style="display: none;">
      <h1 class="text-2xl font-bold text-gray-900">รายการโปรโมชั่นทั้งหมด</h1>
    </div>

    <!-- Filters -->
    <div class="card mb-6">
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">หมวดหมู่</label>
          <select v-model="filters.category" @change="loadSubscriptions" class="form-select">
            <option value="">ทั้งหมด</option>
            <option v-for="category in categories" :key="category" :value="category">
              {{ category }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">ค่ายมือถือ</label>
          <select v-model="filters.carrier" @change="loadSubscriptions" class="form-select">
            <option value="">ทั้งหมด</option>
            <option v-for="carrier in carriers" :key="carrier" :value="carrier">
              {{ carrier }}
            </option>
          </select>
        </div>
        <div class="flex items-end">
          <button @click="clearFilters" class="btn-secondary">
            ล้างตัวกรอง
          </button>
        </div>
      </div>
    </div>

    <!-- Subscriptions List -->
    <div class="card">
      <div v-if="loading" class="text-center py-4">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
        <p class="mt-2 text-gray-600">กำลังโหลด...</p>
      </div>

      <div v-else-if="subscriptions.length === 0" class="text-center py-8">
        <p class="text-gray-500">ไม่พบข้อมูลโปรโมชั่น</p>
        <NuxtLink to="/add" class="btn-primary mt-4 inline-block">
          เพิ่มโปรโมชั่นแรก
        </NuxtLink>
      </div>

      <div v-else class="overflow-x-auto">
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
                สถานะ
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                จัดการ
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="subscription in subscriptions" :key="subscription.id">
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
                <span :class="getStatusClass(subscription.expiry_date)" class="px-2 py-1 text-xs font-semibold rounded-full">
                  {{ getStatus(subscription.expiry_date) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-2">
                <NuxtLink
                  :to="`/edit/${subscription.id}`"
                  class="text-blue-600 hover:text-blue-900"
                >
                  แก้ไข
                </NuxtLink>
                <button
                  @click="deleteSubscription(subscription.id)"
                  class="text-red-600 hover:text-red-900"
                >
                  ลบ
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="total > limit" class="mt-6 flex justify-between items-center">
        <div class="text-sm text-gray-700">
          แสดง {{ (page - 1) * limit + 1 }} ถึง {{ Math.min(page * limit, total) }} จาก {{ total }} รายการ
        </div>
        <div class="flex space-x-2">
          <button
            @click="changePage(page - 1)"
            :disabled="page <= 1"
            class="btn-secondary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            ก่อนหน้า
          </button>
          <button
            @click="changePage(page + 1)"
            :disabled="page * limit >= total"
            class="btn-secondary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            ถัดไป
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { format, isAfter, differenceInDays } from 'date-fns'
import th from 'date-fns/locale/th/index.js'

const { getSubscriptions, deleteSubscription: apiDeleteSubscription, getCategories, getCarriers } = useApi()

const subscriptions = ref([])
const categories = ref([])
const carriers = ref([])
const loading = ref(false)
const filters = ref({
  category: '',
  carrier: ''
})
const page = ref(1)
const limit = ref(10)
const total = ref(0)

const loadSubscriptions = async () => {
  loading.value = true
  try {
    const response = await getSubscriptions({
      ...filters.value,
      page: page.value,
      limit: limit.value
    })
    subscriptions.value = response.data
    total.value = response.total || 0
  } catch (error) {
    console.error('Error loading subscriptions:', error)
  } finally {
    loading.value = false
  }
}

const loadCategories = async () => {
  try {
    categories.value = await getCategories()
  } catch (error) {
    console.error('Error loading categories:', error)
  }
}

const loadCarriers = async () => {
  try {
    carriers.value = await getCarriers()
  } catch (error) {
    console.error('Error loading carriers:', error)
  }
}

const clearFilters = () => {
  filters.value = {
    category: '',
    carrier: ''
  }
  page.value = 1
  loadSubscriptions()
}

const changePage = (newPage) => {
  page.value = newPage
  loadSubscriptions()
}

const deleteSubscription = async (id) => {
  if (confirm('คุณแน่ใจหรือไม่ที่จะลบโปรโมชั่นนี้?')) {
    try {
      await apiDeleteSubscription(id)
      await loadSubscriptions()
    } catch (error) {
      console.error('Error deleting subscription:', error)
      alert('เกิดข้อผิดพลาดในการลบข้อมูล')
    }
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

const getStatus = (expiryDate) => {
  const now = new Date()
  const expiry = new Date(expiryDate)
  const daysLeft = differenceInDays(expiry, now)

  if (daysLeft < 0) return 'หมดอายุแล้ว'
  if (daysLeft <= 5) return 'ใกล้หมดอายุ'
  return 'ปกติ'
}

const getStatusClass = (expiryDate) => {
  const now = new Date()
  const expiry = new Date(expiryDate)
  const daysLeft = differenceInDays(expiry, now)

  if (daysLeft < 0) return 'bg-red-100 text-red-800'
  if (daysLeft <= 5) return 'bg-yellow-100 text-yellow-800'
  return 'bg-green-100 text-green-800'
}

onMounted(() => {
  // Auto redirect to dashboard after 2 seconds
  setTimeout(() => {
    navigateTo('/dashboard')
  }, 2000)

  loadSubscriptions()
  loadCategories()
  loadCarriers()
})

watch([filters], () => {
  page.value = 1
  loadSubscriptions()
}, { deep: true })
</script>