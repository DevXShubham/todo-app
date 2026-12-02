import http from 'k6/http';
import { check } from 'k6';

const baseURL = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/$/, '');

export const options = {
	vus: Number(__ENV.VUS || 10),
	duration: __ENV.DURATION || '1m',
	thresholds: {
		http_req_failed: ['rate<0.01'],
		http_req_duration: ['p(95)<500'],
	},
};

const jsonHeaders = { headers: { 'Content-Type': 'application/json' } };

export default function () {
	const suffix = `${__VU}-${__ITER}`;
	const createResponse = http.post(
		`${baseURL}/todos`,
		JSON.stringify({
			title: `k6 task ${suffix}`,
			description: 'Created by the k6 load test',
			status: 'pending',
		}),
		jsonHeaders,
	);

	const created = check(createResponse, {
		'create returns 201': (response) => response.status === 201,
	});
	if (!created) return;

	let task;
	try {
		task = createResponse.json();
	} catch (_) {
		check(null, { 'create returns a task ID': () => false });
		return;
	}
	if (!task || !task.id) {
		check(null, { 'create returns a task ID': () => false });
		return;
	}

	const taskURL = `${baseURL}/todos/${encodeURIComponent(task.id)}`;

	const getResponse = http.get(taskURL);
	check(getResponse, {
		'get returns 200': (response) => response.status === 200,
		'get returns the created task': (response) => {
			try {
				return response.json().id === task.id;
			} catch (_) {
				return false;
			}
		},
	});

	const listResponse = http.get(`${baseURL}/todos`);
	check(listResponse, {
		'list returns 200': (response) => response.status === 200,
	});

	const updateResponse = http.patch(
		taskURL,
		JSON.stringify({
			id: task.id,
			title: `Updated k6 task ${suffix}`,
			description: 'Updated by the k6 load test',
			status: 'completed',
		}),
		jsonHeaders,
	);
	check(updateResponse, {
		'update returns 200': (response) => response.status === 200,
	});

	const deleteResponse = http.del(taskURL);
	check(deleteResponse, {
		'delete returns 204': (response) => response.status === 204,
	});
}
