// Dipasang lewat NODE_OPTIONS=--require, jadi jalan sebelum satu baris pun kode API lama.
// Tujuannya: tidak ada email atau koneksi keluar sungguhan selama uji.
'use strict'
const net = require('net')
const path = require('path')
const mail = path.join(process.cwd(), 'node_modules/@adonisjs/mail')

// 1. Transport apa pun yang diminta diganti jsonTransport: pesan hanya diubah menjadi JSON di memori.
const nodemailer = require(require.resolve('nodemailer', { paths: [mail] }))
const createTransport = nodemailer.createTransport
nodemailer.createTransport = () => {
  const transport = createTransport({ jsonTransport: true })
  const sendMail = transport.sendMail
  transport.sendMail = function (message, ...rest) {
    console.log(`[parity] email ditahan: ${message.subject}`)
    return sendMail.call(this, message, ...rest)
  }
  return transport
}

// 2. Pengaman kedua: socket hanya boleh ke database uji. SMTP dan MySQL port lain diblokir.
const connect = net.Socket.prototype.connect
net.Socket.prototype.connect = function (...args) {
  let o = Array.isArray(args[0]) ? args[0][0] : args[0]
  if (typeof o !== 'object') o = { port: args[0], host: args[1] }
  const local = ['127.0.0.1', 'localhost', undefined].includes(o.host)
  if (local && String(o.port) === process.env.PARITY_DB_PORT) return connect.apply(this, args)
  console.log(`[parity] koneksi diblokir: ${o.path || o.host + ':' + o.port}`)
  process.nextTick(() => this.destroy(Object.assign(new Error('diblokir parity'), { code: 'ECONNREFUSED' })))
  return this
}

// 3. Bukti lewat driver SMTP milik Adonis sendiri. Runner menolak mengirim request sebelum baris ini muncul.
const Smtp = require(path.join(mail, 'src/Mail/Drivers/Smtp.js'))
const driver = new Smtp()
driver.setConfig({ pool: true, host: 'smtp.invalid', port: 465, secure: true })
driver.send({ from: 'a@example.com', to: 'b@example.com', subject: 'x', text: 'x' }).then((info) => {
  if (driver.transporter.transporter.name !== 'JSONTransport' || JSON.parse(info.message).subject !== 'x') {
    throw new Error('stub email tidak terpasang')
  }
  console.log('[parity] email dialihkan ke jsonTransport')
}).catch((e) => { console.log('[parity] ' + e.message); process.exit(1) })
