import { PrismaClient } from '@/lib/prisma/client';
import { PrismaPg } from '@prisma/adapter-pg';

const globalForPrisma = globalThis as unknown as {
    prisma?: PrismaClient;
};
const adapter = new PrismaPg({
    connectionString: "postgresql://postgres:66d4eRneJ1kdIQRQ0ouR+stfsIHG8YrWmlBNRG4cyMyTw4Uj@172.10.200.1:5432/2lnk",
});
const prisma = globalForPrisma.prisma ?? new PrismaClient({ adapter });

if (process.env.NODE_ENV !== 'production') {
    globalForPrisma.prisma = prisma;
}

export default prisma;
