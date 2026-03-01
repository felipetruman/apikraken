export const metadata = {
  title: 'ApiKraken - O Shodan das APIs',
  description: 'Descubra e monitore endpoints de APIs em todo o mundo',
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="pt-BR">
      <body className="antialiased">{children}</body>
    </html>
  );
}
