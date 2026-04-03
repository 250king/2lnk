import * as argon2 from 'argon2';

const main = async () => {
    console.log(await argon2.hash('OhkATAPG'));
};

main().then();
