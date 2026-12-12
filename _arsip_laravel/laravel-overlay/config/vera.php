<?php

return [
    // Alamat layanan NLP (FastAPI). Di Docker Compose: http://nlp:8000
    'nlp_url' => env('NLP_URL', 'http://127.0.0.1:8001'),
    'nlp_timeout' => (int) env('NLP_TIMEOUT', 60),
    // Metode analisis bawaan: baseline | embedding
    'default_method' => env('NLP_METHOD', 'baseline'),
    'levels' => [0, 1, 2],
];
