// Script to add 8 more phone number records to reach 13 total
// Connect to mobile_subscription database

db = db.getSiblingDB('mobile_subscription');

// Additional 8 phone number records to make 13 total
const additionalData = [
  {
    phone_number: '085-777-8888',
    category: 'เบอร์โปรเสริม',
    carrier: 'AIS',
    promotion: 'เน็ตไม่อั่น 25GB',
    price: 249,
    start_date: new Date('2024-09-10'),
    expiry_date: new Date('2024-10-10'),
    sim_expiry_date: new Date('2025-09-10'),
    created_at: new Date()
  },
  {
    phone_number: '086-444-5555',
    category: 'เบอร์ IoT',
    carrier: 'TRUE',
    promotion: 'IoT Package 5GB',
    price: 99,
    start_date: new Date('2024-09-05'),
    expiry_date: new Date('2024-10-05'),
    sim_expiry_date: new Date('2025-09-05'),
    created_at: new Date()
  },
  {
    phone_number: '087-666-7777',
    category: 'เบอร์แอดมิน',
    carrier: 'DTAC',
    promotion: 'เน็ตไม่อั่น 40GB',
    price: 349,
    start_date: new Date('2024-09-08'),
    expiry_date: new Date('2024-10-08'),
    sim_expiry_date: new Date('2025-09-08'),
    created_at: new Date()
  },
  {
    phone_number: '088-999-0000',
    category: 'เบอร์ซัพพอร์ต',
    carrier: 'AIS',
    promotion: 'เน็ตไม่อั่น 60GB',
    price: 449,
    start_date: new Date('2024-09-12'),
    expiry_date: new Date('2024-10-12'),
    sim_expiry_date: new Date('2025-09-12'),
    created_at: new Date()
  },
  {
    phone_number: '089-123-9876',
    category: 'เบอร์ทดลอง',
    carrier: 'NT',
    promotion: 'ทดลองใช้ 10GB',
    price: 79,
    start_date: new Date('2024-09-28'),
    expiry_date: new Date('2024-10-28'),
    sim_expiry_date: new Date('2025-09-28'),
    created_at: new Date()
  },
  {
    phone_number: '061-555-1234',
    category: 'เบอร์หลัก',
    carrier: 'TRUE',
    promotion: 'เน็ตไม่อั่น 80GB',
    price: 529,
    start_date: new Date('2024-09-18'),
    expiry_date: new Date('2024-10-18'),
    sim_expiry_date: new Date('2025-09-18'),
    created_at: new Date()
  },
  {
    phone_number: '062-888-4321',
    category: 'เบอร์สำรอง',
    carrier: 'DTAC',
    promotion: 'เน็ตไม่อั่น 35GB',
    price: 319,
    start_date: new Date('2024-09-22'),
    expiry_date: new Date('2024-10-22'),
    sim_expiry_date: new Date('2025-09-22'),
    created_at: new Date()
  },
  {
    phone_number: '063-777-1111',
    category: 'เบอร์ลูกค้า',
    carrier: 'AIS',
    promotion: 'เน็ตไม่อั่น 45GB',
    price: 379,
    start_date: new Date('2024-09-26'),
    expiry_date: new Date('2024-10-26'),
    sim_expiry_date: new Date('2025-09-26'),
    created_at: new Date()
  }
];

// Insert the additional data
try {
  const result = db.subscriptions.insertMany(additionalData);
  print(`Successfully inserted ${result.insertedIds.length} additional phone number records`);
  print(`Total phone numbers in database: ${db.subscriptions.countDocuments()}`);

  // Show all phone numbers
  print('\nAll phone numbers in database:');
  db.subscriptions.find({}, {phone_number: 1, category: 1, carrier: 1, promotion: 1, price: 1, _id: 0}).forEach(
    function(doc) {
      print(`${doc.phone_number} - ${doc.category} - ${doc.carrier} - ${doc.promotion} - ฿${doc.price}`);
    }
  );
} catch (error) {
  print('Error inserting data:', error);
}