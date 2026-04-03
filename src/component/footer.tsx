import {Divider} from "@heroui/divider";
import {Button} from "@heroui/button";
import Link from "next/link";
import {env} from "std-env";

export const Footer = () => {
    return (
        <div className="flex flex-col items-center gap-4 w-full px-4">
            <Divider className="w-full max-w-md bg-default-200"/>
            <div className="flex flex-wrap justify-center items-center gap-1 text-tiny text-default-400">
                <span>&copy;250king</span>
                {env.RECORD_NUM ? (
                    <>
                        <span className="mx-1">·</span>
                        <Link href="https://beian.miit.gov.cn/">
                            <Button variant="light" size="sm" className="text-tiny text-default-400">
                                {env.RECORD_NUM}
                            </Button>
                        </Link>
                    </>
                ) : null}
            </div>
        </div>
    );
}
