<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('assignments', function (Blueprint $table) {
            $table->id();
            $table->foreignId('user_id')->constrained()->cascadeOnDelete(); // dosen pembuat
            $table->string('title');
            $table->text('description')->nullable();
            $table->text('prompt_text')->nullable();      // perintah yang diberikan ke AI
            $table->unsignedInteger('max_chars')->default(3000);
            $table->timestamps();
        });

        Schema::create('ai_outputs', function (Blueprint $table) {
            $table->id();
            $table->foreignId('assignment_id')->constrained()->cascadeOnDelete();
            $table->string('title');
            $table->longText('content');
            $table->timestamps();
        });

        Schema::create('indicators', function (Blueprint $table) {
            $table->id();
            $table->foreignId('assignment_id')->constrained()->cascadeOnDelete();
            $table->string('name');
            $table->json('keywords')->nullable();
            $table->unsignedSmallInteger('position')->default(1);
            $table->timestamps();
        });

        Schema::create('rubric_levels', function (Blueprint $table) {
            $table->id();
            $table->foreignId('indicator_id')->constrained()->cascadeOnDelete();
            $table->unsignedTinyInteger('level'); // 0, 1, 2
            $table->text('description');
            $table->timestamps();
            $table->unique(['indicator_id', 'level']);
        });

        Schema::create('responses', function (Blueprint $table) {
            $table->id();
            $table->foreignId('assignment_id')->constrained()->cascadeOnDelete();
            $table->string('participant_code', 20)->index(); // hanya kode, bukan identitas
            $table->text('content');
            $table->timestamp('submitted_at')->nullable();
            $table->timestamps();
            $table->unique(['assignment_id', 'participant_code']);
        });

        Schema::create('analyses', function (Blueprint $table) {
            $table->id();
            $table->foreignId('response_id')->constrained()->cascadeOnDelete();
            $table->foreignId('indicator_id')->constrained()->cascadeOnDelete();
            $table->unsignedTinyInteger('level');
            $table->text('evidence')->nullable();
            $table->float('confidence')->default(0);
            $table->float('score_level1')->default(0);
            $table->float('score_level2')->default(0);
            $table->string('method', 20);          // baseline | embedding
            $table->string('model_version', 40);
            $table->timestamps();
            $table->unique(['response_id', 'indicator_id', 'method']);
        });

        Schema::create('human_ratings', function (Blueprint $table) {
            $table->id();
            $table->foreignId('response_id')->constrained()->cascadeOnDelete();
            $table->foreignId('indicator_id')->constrained()->cascadeOnDelete();
            $table->foreignId('rater_id')->constrained('users')->cascadeOnDelete();
            $table->unsignedTinyInteger('level');
            $table->timestamps();
            $table->unique(['response_id', 'indicator_id', 'rater_id']);
        });

        // Skor akhir setelah penyelesaian perbedaan antarpenilai (data acuan).
        Schema::create('final_ratings', function (Blueprint $table) {
            $table->id();
            $table->foreignId('response_id')->constrained()->cascadeOnDelete();
            $table->foreignId('indicator_id')->constrained()->cascadeOnDelete();
            $table->unsignedTinyInteger('level');
            $table->foreignId('decided_by')->constrained('users')->cascadeOnDelete();
            $table->text('note')->nullable();
            $table->timestamps();
            $table->unique(['response_id', 'indicator_id']);
        });
    }

    public function down(): void
    {
        foreach (['final_ratings', 'human_ratings', 'analyses', 'responses', 'rubric_levels', 'indicators', 'ai_outputs', 'assignments'] as $t) {
            Schema::dropIfExists($t);
        }
    }
};
