<?php

namespace App\Services;

/**
 * Ukuran kesesuaian untuk keluaran ordinal (tingkat 0..K-1).
 * Murni PHP tanpa ketergantungan framework agar mudah diuji.
 */
class Agreement
{
    /** Matriks kebingungan [acuan][prediksi]. */
    public static function confusion(array $ref, array $pred, int $k = 3): array
    {
        $m = array_fill(0, $k, array_fill(0, $k, 0));
        foreach (array_keys($ref) as $i) {
            $m[(int) $ref[$i]][(int) $pred[$i]]++;
        }

        return $m;
    }

    /** Weighted kappa dengan bobot kuadrat; null bila tidak terdefinisi. */
    public static function weightedKappa(array $a, array $b, int $k = 3): ?float
    {
        $n = count($a);
        if ($n === 0) {
            return null;
        }
        $o = self::confusion($a, $b, $k);
        $rows = array_map('array_sum', $o);
        $cols = [];
        for ($j = 0; $j < $k; $j++) {
            $cols[$j] = array_sum(array_column($o, $j));
        }
        $num = 0.0;
        $den = 0.0;
        for ($i = 0; $i < $k; $i++) {
            for ($j = 0; $j < $k; $j++) {
                $w = (($i - $j) / ($k - 1)) ** 2;
                $num += $w * $o[$i][$j];
                $den += $w * $rows[$i] * $cols[$j] / $n;
            }
        }
        if ($den == 0.0) {
            return null;
        }

        return 1.0 - $num / $den;
    }

    public static function exactAgreement(array $a, array $b): ?float
    {
        $n = count($a);
        if ($n === 0) {
            return null;
        }
        $same = 0;
        foreach (array_keys($a) as $i) {
            $same += ((int) $a[$i] === (int) $b[$i]) ? 1 : 0;
        }

        return $same / $n;
    }

    /** Kesepakatan dengan selisih paling banyak satu tingkat. */
    public static function adjacentAgreement(array $a, array $b): ?float
    {
        $n = count($a);
        if ($n === 0) {
            return null;
        }
        $ok = 0;
        foreach (array_keys($a) as $i) {
            $ok += (abs((int) $a[$i] - (int) $b[$i]) <= 1) ? 1 : 0;
        }

        return $ok / $n;
    }

    /** Precision, recall, F1 per kelas dan macro-F1. $ref adalah acuan. */
    public static function classReport(array $ref, array $pred, int $k = 3): array
    {
        $o = self::confusion($ref, $pred, $k);
        $report = [];
        $f1s = [];
        for ($c = 0; $c < $k; $c++) {
            $tp = $o[$c][$c];
            $predCount = array_sum(array_column($o, $c));
            $refCount = array_sum($o[$c]);
            $p = $predCount > 0 ? $tp / $predCount : null;
            $r = $refCount > 0 ? $tp / $refCount : null;
            $f = ($p !== null && $r !== null && ($p + $r) > 0) ? 2 * $p * $r / ($p + $r) : null;
            $report[$c] = ['precision' => $p, 'recall' => $r, 'f1' => $f, 'support' => $refCount];
            if ($refCount > 0) {
                $f1s[] = $f ?? 0.0;
            }
        }

        return ['classes' => $report, 'macro_f1' => $f1s ? array_sum($f1s) / count($f1s) : null];
    }
}
