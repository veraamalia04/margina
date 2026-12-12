<?php

namespace App\Services;

use App\Models\Analysis;
use App\Models\Assignment;
use App\Models\FinalRating;
use App\Models\HumanRating;

/**
 * Data acuan: skor akhir hasil kesepakatan penilai.
 * - Bila ada keputusan akhir (adjudikasi), itu yang dipakai.
 * - Bila minimal dua penilai dan semuanya sama, itu yang dipakai.
 * - Selain itu belum ada acuan (menunggu adjudikasi).
 */
class ReferenceData
{
    /** @return array{levels: array<string,int>, pending: array<string,array>} kunci "responseId-indicatorId" */
    public static function reference(Assignment $assignment): array
    {
        $ids = $assignment->responses()->pluck('id');
        $ratings = HumanRating::whereIn('response_id', $ids)->orderBy('rater_id')->get()
            ->groupBy(fn ($r) => $r->response_id.'-'.$r->indicator_id);
        $finals = FinalRating::whereIn('response_id', $ids)->get()
            ->keyBy(fn ($f) => $f->response_id.'-'.$f->indicator_id);

        $levels = [];
        $pending = [];
        foreach ($ratings as $key => $group) {
            if (isset($finals[$key])) {
                $levels[$key] = (int) $finals[$key]->level;
            } elseif ($group->count() >= 2 && $group->pluck('level')->unique()->count() === 1) {
                $levels[$key] = (int) $group->first()->level;
            } elseif ($group->count() >= 2) {
                $pending[$key] = $group->pluck('level', 'rater_id')->all();
            }
        }
        foreach ($finals as $key => $f) {
            $levels[$key] = (int) $f->level; // keputusan akhir selalu berlaku
            unset($pending[$key]);
        }

        return ['levels' => $levels, 'pending' => $pending];
    }

    /** Pasangan (acuan, sistem) per respons dan indikator untuk metode tertentu. */
    public static function pairs(Assignment $assignment, string $method): array
    {
        $ref = self::reference($assignment)['levels'];
        $responses = $assignment->responses()->get()->keyBy('id');
        $analyses = Analysis::whereIn('response_id', $responses->keys())->where('method', $method)->get();
        $indicators = $assignment->indicators()->get()->keyBy('id');

        $rows = [];
        foreach ($analyses as $a) {
            $key = $a->response_id.'-'.$a->indicator_id;
            if (! isset($ref[$key]) || ! isset($indicators[$a->indicator_id])) {
                continue;
            }
            $resp = $responses[$a->response_id];
            $rows[] = [
                'response_id' => $a->response_id,
                'participant_code' => $resp->participant_code,
                'indicator_id' => $a->indicator_id,
                'indicator' => $indicators[$a->indicator_id]->name,
                'ref' => $ref[$key],
                'sys' => (int) $a->level,
                'evidence' => $a->evidence,
                'length' => mb_strlen($resp->content),
            ];
        }

        return $rows;
    }

    /** Pasangan skor dua penilai pertama untuk kesepakatan antarpenilai. */
    public static function interRaterPairs(Assignment $assignment): array
    {
        $ids = $assignment->responses()->pluck('id');
        $groups = HumanRating::whereIn('response_id', $ids)->orderBy('rater_id')->get()
            ->groupBy(fn ($r) => $r->response_id.'-'.$r->indicator_id);
        $a = [];
        $b = [];
        foreach ($groups as $g) {
            if ($g->count() >= 2) {
                $a[] = (int) $g[0]->level;
                $b[] = (int) $g[1]->level;
            }
        }

        return [$a, $b];
    }
}
