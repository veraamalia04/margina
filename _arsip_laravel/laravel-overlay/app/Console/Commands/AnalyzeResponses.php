<?php

namespace App\Console\Commands;

use App\Models\StudentResponse;
use App\Services\AnalysisService;
use Illuminate\Console\Command;

class AnalyzeResponses extends Command
{
    protected $signature = 'vera:analyze {--method=baseline : baseline atau embedding} {--assignment= : ID tugas (opsional)}';

    protected $description = 'Menganalisis semua respons (atau satu tugas) dengan layanan NLP';

    public function handle(AnalysisService $analysis): int
    {
        $query = StudentResponse::query()->with('assignment');
        if ($id = $this->option('assignment')) {
            $query->where('assignment_id', $id);
        }
        $method = $this->option('method');
        $n = 0;
        foreach ($query->get() as $response) {
            try {
                $analysis->run($response, $method);
                $n++;
            } catch (\Throwable $e) {
                $this->error("Respons {$response->id}: ".$e->getMessage());

                return self::FAILURE;
            }
        }
        $this->info("$n respons dianalisis dengan metode $method.");

        return self::SUCCESS;
    }
}
