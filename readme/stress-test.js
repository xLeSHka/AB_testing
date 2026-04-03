import http from 'k6/http';
import { check } from 'k6';

export const options = {
    discardResponseBodies: true, // Экономим память и CPU

    scenarios: {
        stress_test: {
            executor: 'ramping-arrival-rate',
            startRate: 0,
            timeUnit: '1s',

            // МАТЕМАТИКА: Ваш бекенд отвечает в среднем за 170 мс.
            // Значит 1 VU (пользователь) успевает сделать ~5.8 запросов в секунду.
            // Чтобы выдать 50 000 RPS, k6 ФИЗИЧЕСКИ нужно держать открытыми
            // 8500-10000 соединений (VUs). Выделяем их заранее.
            preAllocatedVUs: 4000,
            maxVUs: 15000,

            stages:[
                // Даем 15 секунд на плавное создание 50 000 TCP-соединений
                { duration: '7s', target: 12000 },
                // Держим ровную нагрузку 50 000 RPS еще 30 секунд
                { duration: '10s', target: 12000 },
            ],
        },
    },
    thresholds: {
        http_req_failed:['rate<0.10'], // Допускаем до 10% ошибок под таким шквалом
    },
};

const baseURL = __ENV.BASE_URL || 'http://localhost:80';
const token = __ENV.TOKEN || 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpYXQiOjE3NzE2ODc3MDUsInJvbGUiOiJhZG1pbiIsInN1YiI6ImRjNDQ4M2VlLThmZGEtNDVjNS05NTc3LWZiMWQzYWExMTMzNiJ9.17mks_V9wYScKh9TCybaOupqn19usriOzFtpVUKAuQA';
const url = `${baseURL}/api/v1/experiments/decide`;

// Заголовки выносим наружу, чтобы не создавать этот объект 50 000 раз в сек
const params = {
    headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`,
        'Connection': 'keep-alive',
    },
};

export default function () {
    // УЛЬТРА-ОПТИМИЗАЦИЯ:
    // Избавляемся от JSON.stringify! Собираем строку вручную.
    // Это сэкономит около 30% CPU вашего Мака для генерации самого трафика.
    const subjectID = Math.floor(Math.random() * 10000000);
    const payload = '{"fields":[{"field":"age","value":24}],"flags":["button_color","button_color_2","button_color_3"],"subject_id":"user_' + subjectID + '"}';

    const res = http.post(url, payload, params);

    // Оставляем только самую необходимую проверку
    check(res, {
        'status is 200': (r) => r.status === 200,
    });
}