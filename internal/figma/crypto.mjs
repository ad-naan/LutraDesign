// Figma's sandboxed iframe exposes getRandomValues but may lack SubtleCrypto.
import {gcm} from '@noble/ciphers/aes';
import {sha256} from '@noble/hashes/sha256';
import {hmac} from '@noble/hashes/hmac';

export function pair(secret){
  const encode=s=>new TextEncoder().encode(s);
  const key=encode(secret);
  const sign=(prefix,body=new Uint8Array())=>hmac.create(sha256,key)
    .update(encode(prefix+'\n')).update(new Uint8Array(body)).digest();
  const replyKey=sign('reply-key');
  function seal(stamp,message){
    const iv=sha256(encode(stamp)).subarray(0,12);
    return gcm(replyKey,iv).encrypt(encode(JSON.stringify(message)));
  }
  return {sign,seal};
}
