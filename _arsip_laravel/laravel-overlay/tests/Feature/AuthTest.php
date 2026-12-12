<?php

namespace Tests\Feature;

use App\Models\User;

class AuthTest extends VeraTestCase
{
    /** TC-01 */
    public function test_login_with_correct_password_goes_to_dashboard(): void
    {
        $user = User::factory()->create(['role' => 'dosen', 'password' => 'rahasia123']);
        $this->post('/login', ['email' => $user->email, 'password' => 'rahasia123'])->assertRedirect(route('dashboard'));
        $this->assertAuthenticatedAs($user);
        $this->get('/dashboard')->assertOk();
    }

    /** TC-02 */
    public function test_login_with_wrong_password_is_rejected(): void
    {
        $user = User::factory()->create(['role' => 'dosen', 'password' => 'rahasia123']);
        $this->from('/login')->post('/login', ['email' => $user->email, 'password' => 'salah'])
            ->assertRedirect('/login')->assertSessionHasErrors('email');
        $this->assertGuest();
    }

    public function test_guest_is_redirected_to_login(): void
    {
        $this->get('/dashboard')->assertRedirect('/login');
    }

    public function test_admin_can_create_account_and_student_gets_participant_code(): void
    {
        $admin = $this->user('admin');
        $this->actingAs($admin)->post(route('admin.users.store'), [
            'name' => 'Budi', 'email' => 'budi@vera.test', 'password' => 'password123', 'role' => 'mahasiswa',
        ])->assertRedirect(route('admin.users.index'));
        $budi = User::where('email', 'budi@vera.test')->first();
        $this->assertMatchesRegularExpression('/^P-\d{4}$/', $budi->participantCode());
    }

    public function test_non_admin_cannot_manage_accounts(): void
    {
        $this->actingAs($this->user('dosen'))->get(route('admin.users.index'))->assertForbidden();
        $this->actingAs($this->user('mahasiswa'))->get(route('admin.users.index'))->assertForbidden();
    }
}
