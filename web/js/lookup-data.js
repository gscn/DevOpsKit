/**
 * 速查表与网络工具静态数据
 */
window.PORT_LIST = [
  { port: 22, proto: 'TCP', name: 'SSH', desc: '安全外壳' },
  { port: 80, proto: 'TCP', name: 'HTTP', desc: '超文本传输' },
  { port: 443, proto: 'TCP', name: 'HTTPS', desc: '安全 HTTP' },
  { port: 3306, proto: 'TCP', name: 'MySQL', desc: 'MySQL 数据库' },
  { port: 5432, proto: 'TCP', name: 'PostgreSQL', desc: 'PostgreSQL 数据库' },
  { port: 6379, proto: 'TCP', name: 'Redis', desc: 'Redis 缓存' },
  { port: 27017, proto: 'TCP', name: 'MongoDB', desc: 'MongoDB 数据库' },
  { port: 8080, proto: 'TCP', name: 'HTTP-Alt', desc: '备用 HTTP' },
  { port: 8443, proto: 'TCP', name: 'HTTPS-Alt', desc: '备用 HTTPS' },
  { port: 53, proto: 'UDP/TCP', name: 'DNS', desc: '域名解析' },
  { port: 25, proto: 'TCP', name: 'SMTP', desc: '邮件发送' },
  { port: 110, proto: 'TCP', name: 'POP3', desc: '邮件接收' },
  { port: 143, proto: 'TCP', name: 'IMAP', desc: '邮件访问' },
  { port: 5672, proto: 'TCP', name: 'AMQP', desc: 'RabbitMQ' },
  { port: 9092, proto: 'TCP', name: 'Kafka', desc: 'Kafka' },
  { port: 9200, proto: 'TCP', name: 'Elasticsearch', desc: 'ES 默认' }
];

window.HTTP_STATUS_LIST = [
  { code: 200, name: 'OK', desc: '请求成功' },
  { code: 201, name: 'Created', desc: '资源已创建' },
  { code: 204, name: 'No Content', desc: '成功但无返回内容' },
  { code: 301, name: 'Moved Permanently', desc: '永久重定向' },
  { code: 302, name: 'Found', desc: '临时重定向' },
  { code: 304, name: 'Not Modified', desc: '资源未修改，使用缓存' },
  { code: 400, name: 'Bad Request', desc: '请求格式错误' },
  { code: 401, name: 'Unauthorized', desc: '未授权，需登录' },
  { code: 403, name: 'Forbidden', desc: '禁止访问' },
  { code: 404, name: 'Not Found', desc: '资源不存在' },
  { code: 405, name: 'Method Not Allowed', desc: '方法不允许' },
  { code: 408, name: 'Request Timeout', desc: '请求超时' },
  { code: 429, name: 'Too Many Requests', desc: '请求过于频繁' },
  { code: 500, name: 'Internal Server Error', desc: '服务器内部错误' },
  { code: 502, name: 'Bad Gateway', desc: '网关错误' },
  { code: 503, name: 'Service Unavailable', desc: '服务不可用' },
  { code: 504, name: 'Gateway Timeout', desc: '网关超时' }
];
