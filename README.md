# whatap_live

변경점
 - github codespace에서 작업 진행
 - gemini pro 사용
 - minikube사용x -> 개인서버의 k8s사용
   - codespace에서 이미지 빌드 후 저장 git clone으로 이미지tar파일 가져오기
![codespace - CPU 결과](./image2.png)
![k8s - CPU 결과 및 명령어 과정](./image2.png)
![github codespace](./image3.png)
작업과정 및 이유
1. 현재 사용가능한 서버가 없고, 사용중인 서버는 이미 k8s가 설치되어있어 minikube사용하지 못함
2. 서버가 필요한 상황에서 virtualbox로 vm생성해 작업을 진행하려했으나 os이미지도 없는 상태로 시간이 경과될걸 우려해 개인서버 사용
3. 해당 서버는 golang이 없어 github의 codespace에서 작업 후 clone을 통해 이미지를 전달함 (원래라면 dist폴더는 ignore로 처리)
4. k8s의 서버에 docker가 없고, nerdctl이 없는 관계로 ctr 명령어로 작업진행
5. k8s의 서버는 hostname은 compute인 관계로 compute로 출력됨 (image2.png 참고)
6. golang의 경우 언급된 내용이 없어 ai를 활용해 조건에 맞게 작업을 진행함
7. 