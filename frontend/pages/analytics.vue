<template>
  <div class="px-4 sm:px-0">
    <!-- Header -->
    <div class="mb-8">
      <h1 class="text-3xl font-bold text-gray-900">วิเคราะห์ข้อมูล</h1>
      <p class="mt-2 text-gray-600">รายงานและสถิติการใช้งานเบอร์มือถือ</p>
    </div>

    <!-- Date Range Filter -->
    <div class="card mb-6">
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">วันที่เริ่มต้น</label>
          <input
            v-model="dateRange.start"
            type="date"
            class="form-input"
            @change="loadAnalytics"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">วันที่สิ้นสุด</label>
          <input
            v-model="dateRange.end"
            type="date"
            class="form-input"
            @change="loadAnalytics"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">ช่วงเวลา</label>
          <select v-model="selectedPeriod" @change="applyPeriod" class="form-select">
            <option value="7">7 วันที่แล้ว</option>
            <option value="30">30 วันที่แล้ว</option>
            <option value="90">3 เดือนที่แล้ว</option>
            <option value="365">1 ปีที่แล้ว</option>
            <option value="custom">กำหนดเอง</option>
          </select>
        </div>
        <div class="flex items-end">
          <button @click="exportAnalytics" class="btn-primary w-full">
            <svg class="w-4 h-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path>
            </svg>
            Export รายงาน
          </button>
        </div>
      </div>
    </div>

    <!-- Key Metrics -->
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
            <p class="text-2xl font-bold text-gray-900">{{ analytics.totalNumbers }}</p>
            <p class="text-xs text-green-600">↗ +{{ analytics.newNumbers }} ใหม่</p>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="flex items-center">
          <div class="p-3 bg-green-100 rounded-full">
            <svg class="w-6 h-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1"></path>
            </svg>
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-600">ค่าใช้จ่ายรวม</p>
            <p class="text-2xl font-bold text-gray-900">{{ formatCurrency(analytics.totalCost) }}</p>
            <p class="text-xs text-gray-600">เฉลี่ย {{ formatCurrency(analytics.avgCost) }}/เบอร์</p>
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
            <p class="text-2xl font-bold text-yellow-600">{{ analytics.expiringNumbers }}</p>
            <p class="text-xs text-yellow-600">ใน 5 วันข้างหน้า</p>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="flex items-center">
          <div class="p-3 bg-purple-100 rounded-full">
            <svg class="w-6 h-6 text-purple-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"></path>
            </svg>
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-600">หมวดหมู่</p>
            <p class="text-2xl font-bold text-purple-600">{{ analytics.totalCategories }}</p>
            <p class="text-xs text-purple-600">{{ analytics.activeCategories }} ใช้งาน</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Charts Row -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
      <!-- Category Distribution -->
      <div class="card">
        <h3 class="text-lg font-semibold text-gray-900 mb-4">การกระจายตามหมวดหมู่</h3>
        <div class="space-y-4">
          <div v-for="item in analytics.categoryStats" :key="item.category"
               class="flex items-center justify-between">
            <div class="flex items-center">
              <div class="w-4 h-4 rounded mr-3"
                   :style="{ backgroundColor: getCategoryColor(item.category) }"></div>
              <span class="text-sm text-gray-700">{{ item.category }}</span>
            </div>
            <div class="flex items-center">
              <div class="w-32 bg-gray-200 rounded-full h-2 mr-3">
                <div
                  class="h-2 rounded-full"
                  :style="{
                    width: `${(item.count / analytics.totalNumbers) * 100}%`,
                    backgroundColor: getCategoryColor(item.category)
                  }"
                ></div>
              </div>
              <span class="text-sm font-medium text-gray-900 w-8 text-right">{{ item.count }}</span>
              <span class="text-xs text-gray-500 w-12 text-right ml-2">
                ({{ Math.round((item.count / analytics.totalNumbers) * 100) }}%)
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Carrier Distribution -->
      <div class="card">
        <h3 class="text-lg font-semibold text-gray-900 mb-4">การกระจายตามค่ายมือถือ</h3>
        <div class="space-y-4">
          <div v-for="item in analytics.carrierStats" :key="item.carrier"
               class="flex items-center justify-between">
            <div class="flex items-center">
              <div class="w-4 h-4 rounded mr-3"
                   :style="{ backgroundColor: getCarrierColor(item.carrier) }"></div>
              <span class="text-sm text-gray-700">{{ item.carrier }}</span>
            </div>
            <div class="flex items-center">
              <div class="w-32 bg-gray-200 rounded-full h-2 mr-3">
                <div
                  class="h-2 rounded-full"
                  :style="{
                    width: `${(item.count / analytics.totalNumbers) * 100}%`,
                    backgroundColor: getCarrierColor(item.carrier)
                  }"
                ></div>
              </div>
              <span class="text-sm font-medium text-gray-900 w-8 text-right">{{ item.count }}</span>
              <span class="text-xs text-gray-500 w-12 text-right ml-2">
                ({{ Math.round((item.count / analytics.totalNumbers) * 100) }}%)
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Tables Row -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
      <!-- Top Promotions -->
      <div class="card">
        <h3 class="text-lg font-semibold text-gray-900 mb-4">โปรโมชั่นยอดนิยม</h3>
        <div class="overflow-x-auto">
          <table class="min-w-full">
            <thead>
              <tr class="border-b border-gray-200">
                <th class="text-left py-2 text-sm font-medium text-gray-600">โปรโมชั่น</th>
                <th class="text-right py-2 text-sm font-medium text-gray-600">จำนวน</th>
                <th class="text-right py-2 text-sm font-medium text-gray-600">ราคาเฉลี่ย</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in analytics.topPromotions" :key="item.promotion"
                  class="border-b border-gray-100">
                <td class="py-2 text-sm text-gray-900">{{ item.promotion }}</td>
                <td class="py-2 text-sm text-gray-600 text-right">{{ item.count }}</td>
                <td class="py-2 text-sm text-gray-600 text-right">{{ formatCurrency(item.avgPrice) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Cost Analysis -->
      <div class="card">
        <h3 class="text-lg font-semibold text-gray-900 mb-4">การวิเคราะห์ค่าใช้จ่าย</h3>
        <div class="space-y-4">
          <div class="flex justify-between items-center p-3 bg-blue-50 rounded-lg">
            <span class="text-sm font-medium text-blue-900">ค่าใช้จ่ายรวมทั้งหมด</span>
            <span class="text-lg font-bold text-blue-900">{{ formatCurrency(analytics.totalCost) }}</span>
          </div>
          <div class="flex justify-between items-center p-3 bg-green-50 rounded-lg">
            <span class="text-sm font-medium text-green-900">ค่าใช้จ่ายเฉลี่ยต่อเบอร์</span>
            <span class="text-lg font-bold text-green-900">{{ formatCurrency(analytics.avgCost) }}</span>
          </div>
          <div class="flex justify-between items-center p-3 bg-yellow-50 rounded-lg">
            <span class="text-sm font-medium text-yellow-900">ค่าใช้จ่ายสูงสุด</span>
            <span class="text-lg font-bold text-yellow-900">{{ formatCurrency(analytics.maxCost) }}</span>
          </div>
          <div class="flex justify-between items-center p-3 bg-purple-50 rounded-lg">
            <span class="text-sm font-medium text-purple-900">ค่าใช้จ่ายต่ำสุด</span>
            <span class="text-lg font-bold text-purple-900">{{ formatCurrency(analytics.minCost) }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Expiring Numbers Table -->
    <div class="card">
      <div class="flex justify-between items-center mb-4">
        <h3 class="text-lg font-semibold text-gray-900">เบอร์ที่ใกล้หมดอายุ</h3>
        <NuxtLink to="/expiring" class="text-blue-600 hover:text-blue-800 text-sm">
          ดูทั้งหมด →
        </NuxtLink>
      </div>
      <div v-if="analytics.expiringList.length === 0" class="text-center py-8 text-gray-500">
        ไม่มีเบอร์ที่ใกล้หมดอายุ
      </div>
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">เบอร์</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">หมวดหมู่</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">โปรโมชั่น</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">วันหมดอายุ</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">เหลือเวลา</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="item in analytics.expiringList.slice(0, 10)" :key="item.id">
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                {{ item.phone_number }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ item.category }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ item.promotion }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ formatDate(item.expiry_date) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800">
                  {{ getDaysLeft(item.expiry_date) }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { format, differenceInDays, subDays } from 'date-fns'
import th from 'date-fns/locale/th/index.js'

const { getSubscriptions, getExpiringSoon, exportSubscriptions } = useApi()

const analytics = ref({
  totalNumbers: 0,
  newNumbers: 0,
  totalCost: 0,
  avgCost: 0,
  maxCost: 0,
  minCost: 0,
  expiringNumbers: 0,
  totalCategories: 0,
  activeCategories: 0,
  categoryStats: [],
  carrierStats: [],
  topPromotions: [],
  expiringList: []
})

const dateRange = ref({
  start: format(subDays(new Date(), 30), 'yyyy-MM-dd'),
  end: format(new Date(), 'yyyy-MM-dd')
})

const selectedPeriod = ref('30')
const loading = ref(false)

const loadAnalytics = async () => {
  loading.value = true
  try {
    // Load all subscriptions
    const response = await getSubscriptions({ limit: 1000 })
    const subscriptions = response.data

    // Filter by date range
    const filteredSubs = subscriptions.filter(sub => {
      const createdAt = new Date(sub.created_at || sub.start_date)
      const start = new Date(dateRange.value.start)
      const end = new Date(dateRange.value.end)
      return createdAt >= start && createdAt <= end
    })

    // Calculate basic stats
    analytics.value.totalNumbers = subscriptions.length
    analytics.value.newNumbers = filteredSubs.length
    analytics.value.totalCost = subscriptions.reduce((sum, sub) => sum + sub.price, 0)
    analytics.value.avgCost = analytics.value.totalNumbers > 0 ? analytics.value.totalCost / analytics.value.totalNumbers : 0

    if (subscriptions.length > 0) {
      const prices = subscriptions.map(sub => sub.price)
      analytics.value.maxCost = Math.max(...prices)
      analytics.value.minCost = Math.min(...prices)
    }

    // Calculate expiring numbers
    const now = new Date()
    const expiring = subscriptions.filter(sub => {
      const expiry = new Date(sub.expiry_date)
      const days = differenceInDays(expiry, now)
      return days >= 0 && days <= 5
    })
    analytics.value.expiringNumbers = expiring.length
    analytics.value.expiringList = expiring

    // Category stats
    const categoryCount = {}
    subscriptions.forEach(sub => {
      categoryCount[sub.category] = (categoryCount[sub.category] || 0) + 1
    })
    analytics.value.categoryStats = Object.entries(categoryCount)
      .map(([category, count]) => ({ category, count }))
      .sort((a, b) => b.count - a.count)
    analytics.value.totalCategories = Object.keys(categoryCount).length
    analytics.value.activeCategories = Object.keys(categoryCount).length

    // Carrier stats
    const carrierCount = {}
    subscriptions.forEach(sub => {
      carrierCount[sub.carrier] = (carrierCount[sub.carrier] || 0) + 1
    })
    analytics.value.carrierStats = Object.entries(carrierCount)
      .map(([carrier, count]) => ({ carrier, count }))
      .sort((a, b) => b.count - a.count)

    // Top promotions
    const promotionData = {}
    subscriptions.forEach(sub => {
      if (!promotionData[sub.promotion]) {
        promotionData[sub.promotion] = { count: 0, totalPrice: 0 }
      }
      promotionData[sub.promotion].count++
      promotionData[sub.promotion].totalPrice += sub.price
    })
    analytics.value.topPromotions = Object.entries(promotionData)
      .map(([promotion, data]) => ({
        promotion,
        count: data.count,
        avgPrice: data.totalPrice / data.count
      }))
      .sort((a, b) => b.count - a.count)
      .slice(0, 10)

  } catch (error) {
    console.error('Error loading analytics:', error)
  } finally {
    loading.value = false
  }
}

const applyPeriod = () => {
  if (selectedPeriod.value !== 'custom') {
    const days = parseInt(selectedPeriod.value)
    const end = new Date()
    const start = subDays(end, days)
    dateRange.value.start = format(start, 'yyyy-MM-dd')
    dateRange.value.end = format(end, 'yyyy-MM-dd')
    loadAnalytics()
  }
}

const exportAnalytics = async () => {
  try {
    const blob = await exportSubscriptions({
      format: 'csv',
      start_date: dateRange.value.start,
      end_date: dateRange.value.end
    })

    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.setAttribute('download', `analytics_${dateRange.value.start}_${dateRange.value.end}.csv`)
    document.body.appendChild(link)
    link.click()
    link.remove()
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Error exporting analytics:', error)
    alert('เกิดข้อผิดพลาดในการ Export ข้อมูล')
  }
}

const formatCurrency = (amount) => {
  return new Intl.NumberFormat('th-TH', {
    style: 'currency',
    currency: 'THB'
  }).format(amount)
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

const getCategoryColor = (category) => {
  const colors = {
    'เบอร์หลัก': '#3B82F6',
    'เบอร์สำรอง': '#10B981',
    'เบอร์ลูกค้า': '#8B5CF6',
    'เบอร์ใช้งานแคมเปญ': '#F59E0B',
    'เบอร์ขาย': '#EC4899',
    'เบอร์โปรเสริม': '#6366F1',
    'เบอร์ IoT': '#6B7280',
    'เบอร์แอดมิน': '#EF4444',
    'เบอร์ซัพพอร์ต': '#F97316',
    'เบอร์ทดลอง': '#06B6D4'
  }
  return colors[category] || '#6B7280'
}

const getCarrierColor = (carrier) => {
  const colors = {
    'AIS': '#00C851',
    'TRUE': '#FF4444',
    'DTAC': '#2196F3',
    'NT': '#FF9800'
  }
  return colors[carrier] || '#6B7280'
}

onMounted(() => {
  loadAnalytics()
})

// Set page title
useHead({
  title: 'วิเคราะห์ข้อมูล - ระบบจัดการเบอร์มือถือ'
})
</script>