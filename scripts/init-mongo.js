// MongoDB Initialization Script for Mobile Subscription Management System
// This script runs when MongoDB container first starts

print('Initializing Mobile Subscription Database...');

// Switch to the mobile_subscription database
db = db.getSiblingDB('mobile_subscription');

// Create the main user for the application
db.createUser({
  user: 'app_user',
  pwd: 'app_password123',
  roles: [
    {
      role: 'readWrite',
      db: 'mobile_subscription'
    }
  ]
});

// Create the subscriptions collection with validation schema
db.createCollection('subscriptions', {
  validator: {
    $jsonSchema: {
      bsonType: 'object',
      required: ['phone_number', 'category', 'carrier', 'promotion', 'price', 'start_date', 'expiry_date', 'sim_expiry_date'],
      properties: {
        phone_number: {
          bsonType: 'string',
          pattern: '^[0-9-+() ]+$',
          description: 'Must be a valid phone number format'
        },
        category: {
          bsonType: 'string',
          minLength: 1,
          description: 'Category is required'
        },
        carrier: {
          bsonType: 'string',
          enum: ['AIS', 'TRUE', 'DTAC', 'NT'],
          description: 'Must be one of AIS, TRUE, DTAC, NT'
        },
        promotion: {
          bsonType: 'string',
          minLength: 1,
          description: 'Promotion name is required'
        },
        price: {
          bsonType: 'number',
          minimum: 0,
          description: 'Price must be a positive number'
        },
        start_date: {
          bsonType: 'date',
          description: 'Start date must be a valid date'
        },
        expiry_date: {
          bsonType: 'date',
          description: 'Expiry date must be a valid date'
        },
        sim_expiry_date: {
          bsonType: 'date',
          description: 'SIM expiry date must be a valid date'
        },
        created_at: {
          bsonType: 'date',
          description: 'Created at timestamp'
        }
      }
    }
  }
});

// Create indexes for better performance
db.subscriptions.createIndex({ phone_number: 1 }, { unique: true });
db.subscriptions.createIndex({ category: 1 });
db.subscriptions.createIndex({ carrier: 1 });
db.subscriptions.createIndex({ expiry_date: 1 });
db.subscriptions.createIndex({ sim_expiry_date: 1 });
db.subscriptions.createIndex({ created_at: 1 });

// Create compound indexes for common queries
db.subscriptions.createIndex({ category: 1, carrier: 1 });
db.subscriptions.createIndex({ expiry_date: 1, carrier: 1 });

// Insert sample data for testing (optional - can be removed for production)
const sampleData = [
  {
    phone_number: '080-123-4567',
    category: 'เบอร์หลัก',
    carrier: 'AIS',
    promotion: 'เน็ตไม่อั่น 30GB',
    price: 299,
    start_date: new Date('2024-09-01'),
    expiry_date: new Date('2024-10-01'),
    sim_expiry_date: new Date('2025-09-01'),
    created_at: new Date()
  },
  {
    phone_number: '081-987-6543',
    category: 'เบอร์สำรอง',
    carrier: 'TRUE',
    promotion: 'เน็ตไม่อั่น 50GB',
    price: 399,
    start_date: new Date('2024-09-15'),
    expiry_date: new Date('2024-10-15'),
    sim_expiry_date: new Date('2025-09-15'),
    created_at: new Date()
  },
  {
    phone_number: '082-555-9999',
    category: 'เบอร์ลูกค้า',
    carrier: 'DTAC',
    promotion: 'เน็ตไม่อั่น 20GB',
    price: 199,
    start_date: new Date('2024-09-20'),
    expiry_date: new Date('2024-10-20'),
    sim_expiry_date: new Date('2025-09-20'),
    created_at: new Date()
  },
  {
    phone_number: '083-111-2222',
    category: 'เบอร์ใช้งานแคมเปญ',
    carrier: 'AIS',
    promotion: 'เน็ตไม่อั่น 100GB',
    price: 599,
    start_date: new Date('2024-08-25'),
    expiry_date: new Date('2024-09-24'), // This will be expired for testing
    sim_expiry_date: new Date('2025-08-25'),
    created_at: new Date()
  },
  {
    phone_number: '084-333-4444',
    category: 'เบอร์ขาย',
    carrier: 'NT',
    promotion: 'เน็ตไม่อั่น 15GB',
    price: 149,
    start_date: new Date('2024-09-25'),
    expiry_date: new Date('2024-10-25'),
    sim_expiry_date: new Date('2025-09-25'),
    created_at: new Date()
  }
];

// Insert sample data
db.subscriptions.insertMany(sampleData);

// Create a collection for system settings
db.createCollection('settings');
db.settings.insertOne({
  _id: 'telegram_config',
  bot_token: '',
  chat_id: '',
  notification_enabled: true,
  notification_days_before: 5,
  daily_check_time: '09:00',
  created_at: new Date(),
  updated_at: new Date()
});

// Create a collection for audit logs
db.createCollection('audit_logs');
db.audit_logs.createIndex({ timestamp: 1 });
db.audit_logs.createIndex({ action: 1 });
db.audit_logs.createIndex({ user_id: 1 });

print('Mobile Subscription Database initialized successfully!');
print('Sample data inserted for testing.');
print('Collections created: subscriptions, settings, audit_logs');
print('Indexes created for optimal performance.');