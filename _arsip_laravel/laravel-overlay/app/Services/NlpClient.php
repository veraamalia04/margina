<?php

namespace App\Services;

use Illuminate\Http\Client\ConnectionException;
use Illuminate\Http\Client\RequestException;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\Http;

class NlpClient
{
    /**
     * @param  Collection<int, \App\Models\Indicator>  $indicators  (dengan relasi levels)
     * @throws ConnectionException|RequestException
     */
    public function analyze(string $text, Collection $indicators, string $method = 'baseline'): array
    {
        $payload = [
            'response_text' => $text,
            'method' => $method,
            'indicators' => $indicators->map(fn ($i) => [
                'id' => $i->id,
                'name' => $i->name,
                'keywords' => $i->keywords ?? [],
                'levels' => $i->levels->map(fn ($l) => [
                    'level' => (int) $l->level,
                    'description' => $l->description,
                ])->values()->all(),
            ])->values()->all(),
        ];

        return Http::baseUrl(config('vera.nlp_url'))
            ->timeout(config('vera.nlp_timeout'))
            ->acceptJson()
            ->post('/analyze', $payload)
            ->throw()
            ->json();
    }
}
