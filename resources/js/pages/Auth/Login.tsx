import { Form, Head, usePage } from '@inertiajs/react';
import Brand from '@/components/Brand';
import { TextField } from '@/components/Field';
import ThemeToggle from '@/components/ThemeToggle';

export default function Login() {
    const { status } = usePage().props;

    return (
        <div className="flex min-h-screen items-center justify-center p-6">
            <Head title="Log in" />
            <div className="absolute top-4 right-4">
                <ThemeToggle />
            </div>
            <div className="panel w-full max-w-sm p-8">
                <div className="mb-6 flex items-center gap-2 font-bold">
                    <Brand large />
                </div>
                <h1 className="text-xl font-bold">Log in</h1>
                <p className="mb-6 text-sm text-zinc-500">There's no sign-up. Ask an admin for an account.</p>
                {status && <p className="mb-4 text-sm text-emerald-600">{status}</p>}

                <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <TextField
                                label="Email"
                                name="email"
                                type="email"
                                autoComplete="username"
                                autoFocus
                                error={errors.email}
                            />
                            <TextField
                                label="Password"
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                error={errors.password}
                            />
                            <label className="flex items-center gap-2 text-sm">
                                <input name="remember" type="checkbox" value="1" className="accent-indigo-600" />
                                Remember me
                            </label>
                            <button type="submit" disabled={processing} className="btn btn-primary py-2">
                                Log in
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
